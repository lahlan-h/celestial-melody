#!/usr/bin/env bash
# Copies a release built on this computer to the Pi and installs it, over ONE SSH connection (a key that
# needs a touch for every connection is touched once). Run it on the laptop:
#
#   device/install-release.sh provision <release directory> <selector binary> [--data-size=<GiB>] [--over-v0.2.3] [user@host]
#   device/install-release.sh factory <release directory> [--over-v0.2.3] [user@host]
#
# Both copy the release, the selector (if given) and this device/ folder to ~/celestial-install on the Pi.
#   provision  then runs `sudo device/provision.sh` there: the whole setup of a freshly flashed card, or,
#              run again later, whatever in device/ has changed. The Pi must be restarted afterwards, and
#              this script offers to do it.
#   factory    then runs `sudo device/provision.sh --factory-only`: the release replaces the factory copy
#              in /usr/local/lib/celestial/factory and the display restarts from it at once. The selector,
#              the units and the system settings are not touched. Until the Pi is next restarted it runs
#              the factory copy even if a release installed by the updater is the current one.
#
# Both refuse, before copying anything, a card that is set up for v0.2.3. --over-v0.2.3 goes ahead all the
# same; read "Setting up over a v0.2.3 card" in device/README.md first.
#
# It does not go through the updater: the updater installs only what a registry serves, by digest.
# The host defaults to pi@celestial.local. sudo on the Pi asks for its password in this terminal.
set -euo pipefail

DEVICE_DIRECTORY="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REMOTE_DIRECTORY=celestial-install

usage() {
  sed -n '2,21s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

fail() {
  echo "install-release.sh: $1" >&2
  exit 1
}

mode="${1:-}"
if [[ $# -ge 1 ]]; then
  shift
fi
release=""
selector=""
destination="pi@celestial.local"
# A string, not an array that may stay empty: macOS still ships bash 3.2, where expanding an empty array
# is an error under `set -u`
data_size_option=""
over_first_build_option=""
positional=()

for argument in "$@"; do
  case "$argument" in
    --data-size=*) data_size_option="$argument" ;;
    --over-v0.2.3) over_first_build_option="$argument" ;;
    -*) usage ;;
    *) positional+=("$argument") ;;
  esac
done

case "$mode" in
  provision)
    [[ ${#positional[@]} -ge 2 && ${#positional[@]} -le 3 ]] || usage
    release="${positional[0]}"
    selector="${positional[1]}"
    destination="${positional[2]:-$destination}"
    [[ -f "$selector" ]] || fail "$selector does not exist"
    ;;
  factory)
    [[ ${#positional[@]} -ge 1 && ${#positional[@]} -le 2 && -z "$data_size_option" ]] || usage
    release="${positional[0]}"
    destination="${positional[1]:-$destination}"
    ;;
  *) usage ;;
esac

for name in MANIFEST VERSION app panel updater; do
  [[ -f "$release/$name" ]] || fail "$release/$name does not exist; $release is not a release directory"
done

# Every later ssh goes through this one connection, so the key is asked for once
control_directory="$(mktemp -d /tmp/celestial-ssh.XXXXXX)"
ssh_options=(-o "ControlPath=$control_directory/connection")

close_connection() {
  ssh "${ssh_options[@]}" -O exit "$destination" 2> /dev/null || true
  rm -rf "$control_directory"
}
trap close_connection EXIT

echo "== Connecting to $destination (touch the key now if it asks)"
ssh "${ssh_options[@]}" -o ControlMaster=yes -o ControlPersist=no -f -N "$destination"

# The commands are put together here on purpose: they hold only this script's own fixed names
# shellcheck disable=SC2029
on_pi() {
  ssh "${ssh_options[@]}" "$destination" "$@"
}

if [[ -z "$over_first_build_option" ]]; then
  echo "== Checking that the card is not set up for v0.2.3"
  on_pi "bash -s" < "$DEVICE_DIRECTORY/refuse-v0.2.3-card.sh"
fi

# Stops macOS tar from adding its "._" files beside every file; --no-xattrs below keeps out the
# attributes macOS puts on files, which tar on the Pi would warn about one by one
export COPYFILE_DISABLE=1

echo "== Copying the release, version $(tr -d '[:space:]' < "$release/VERSION"), and device/ to ~/$REMOTE_DIRECTORY"
on_pi "rm -rf $REMOTE_DIRECTORY && mkdir -p $REMOTE_DIRECTORY/release $REMOTE_DIRECTORY/device"
tar -C "$release" --no-xattrs -cf - . | on_pi "tar -xf - -C $REMOTE_DIRECTORY/release"
tar -C "$DEVICE_DIRECTORY" --no-xattrs --exclude ./test -cf - . | on_pi "tar -xf - -C $REMOTE_DIRECTORY/device"

if [[ "$mode" == factory ]]; then
  echo "== Replacing the factory copy and restarting the display from it"
  ssh "${ssh_options[@]}" -t "$destination" \
    "sudo $REMOTE_DIRECTORY/device/provision.sh --factory-only $over_first_build_option $REMOTE_DIRECTORY/release"
  exit
fi

on_pi "cat > $REMOTE_DIRECTORY/selector && chmod 0755 $REMOTE_DIRECTORY/selector" < "$selector"

echo "== Running provision.sh on the Pi"
ssh "${ssh_options[@]}" -t "$destination" \
  "sudo $REMOTE_DIRECTORY/device/provision.sh $data_size_option $over_first_build_option $REMOTE_DIRECTORY/release $REMOTE_DIRECTORY/selector"

if [[ -t 0 ]]; then
  read -r -p "== Restart the Pi now? [y/N] " answer
  if [[ "$answer" == [yY]* ]]; then
    # The connection drops as the Pi goes down, which ssh reports as a failure
    ssh "${ssh_options[@]}" -t "$destination" "sudo reboot" || true
    echo "== Restarting. The panel shows its dot within some seconds of the boot; the pages follow."
  fi
fi
