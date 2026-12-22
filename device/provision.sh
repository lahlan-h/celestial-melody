#!/usr/bin/env bash
# Turns a freshly flashed Raspberry Pi OS Lite (64-bit, Debian 13 "trixie") into the celestial-melody
# device. Run it on the Pi, from a copy of this device/ folder (install-release.sh does both):
#
#   sudo ./provision.sh [--force] [--over-v0.2.3] [--data-size=<GiB>] <release directory> <selector binary>
#   sudo ./provision.sh --factory-only [--over-v0.2.3] <release directory>
#
# The first form sets up everything and is safe to run again: each step leaves alone what is already as
# wanted, and nothing in /data is ever touched once it exists. The Pi must be restarted afterwards.
# The second form only replaces the factory copy of the release and restarts the display from it.
# Both refuse a card that is set up for v0.2.3, unless --over-v0.2.3 is given; --force does not cover that.
#
# device/README.md says why each step is there and where its facts come from.
set -euo pipefail

DEVICE_DIRECTORY="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

INSTALL_DIRECTORY=/usr/local/lib/celestial
FACTORY_DIRECTORY="$INSTALL_DIRECTORY/factory"
SETTINGS_FILE=/etc/celestial/device.env
UNIT_DIRECTORY=/etc/systemd/system
DATA_IMAGE=/var/lib/celestial/data.img
DATA_SIZE_FILE=/var/lib/celestial/data.size
DATA_MOUNT_POINT=/data
BOOT_DIRECTORY=/boot/firmware
BOOT_CONFIG="$BOOT_DIRECTORY/config.txt"
BOOT_COMMAND_LINE="$BOOT_DIRECTORY/cmdline.txt"

PROGRAMS=(app panel updater)
HELPERS=(select-generation start-app unit-kept-failing check-data format-data)

# Periodic jobs that have nothing to do on a device whose software never changes except through its own
# updater, and whose bursts of processes and SD card access would show on the panel. README.md gives the
# reason for each.
MASKED_UNITS=(
  apt-daily.timer apt-daily-upgrade.timer dpkg-db-backup.timer man-db.timer
  fstrim.timer e2scrub_all.timer logrotate.timer rpi-zram-writeback.timer
)

force=no
over_first_build=no
factory_only=no
data_size_gib=4
boot_made_writable=no
left_undone=()

step() {
  echo
  echo "== $1"
}

note() {
  echo "   $1"
}

fail() {
  echo "provision.sh: $1" >&2
  exit 1
}

usage() {
  sed -n '2,12s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

unit_exists() {
  systemctl list-unit-files --no-legend "$1" 2> /dev/null | grep -q .
}

# Replaces a file with the text on standard input and says whether anything changed. Files on the FAT
# boot partition are given no mode: FAT cannot hold one and refuses the attempt.
replace_file() {
  local path="$1" mode="${2:-}" temporary
  temporary="$(mktemp "$path.XXXXXX")"
  cat > "$temporary"
  if [[ -f "$path" ]] && cmp -s "$temporary" "$path"; then
    rm "$temporary"
    note "$path is already as wanted"
    return
  fi
  if [[ -n "$mode" ]]; then
    chmod "$mode" "$temporary"
  fi
  mv "$temporary" "$path"
  note "wrote $path"
}

keep_original() {
  if [[ ! -e "$1.before-celestial" ]]; then
    cp "$1" "$1.before-celestial"
    note "kept the original as $1.before-celestial"
  fi
}

check_platform() {
  step "Checking that this is a Raspberry Pi running Debian trixie, 64-bit"
  local model="" codename architecture
  if [[ -r /proc/device-tree/model ]]; then
    model="$(tr -d '\0' < /proc/device-tree/model)"
  fi
  # shellcheck source=/dev/null
  codename="$(. /etc/os-release && echo "${VERSION_CODENAME:-}")"
  architecture="$(dpkg --print-architecture)"
  note "model: ${model:-unknown}; release: ${codename:-unknown}; architecture: $architecture"

  if [[ "$model" == "Raspberry Pi"* && "$codename" == "trixie" && "$architecture" == "arm64" ]]; then
    return
  fi
  if [[ "$force" == yes ]]; then
    note "this is not such a system; continuing because of --force"
    return
  fi
  fail "this is not a Raspberry Pi running Debian trixie arm64 (pass --force to go on regardless)"
}

# Checks a release directory the way internal/bundle's VerifyHashes does: every file the MANIFEST lists
# is there with its size and SHA-256, and the three programs are listed, executable and report the
# release's version.
verify_release() {
  local directory="$1" hash size name extra version reported program
  local -A listed=()

  [[ -f "$directory/MANIFEST" ]] || fail "$directory has no MANIFEST; it is not a release directory"

  while read -r hash size name extra; do
    if [[ -z "$name" || -n "$extra" || "$name" == */* || "$name" == "." || "$name" == ".." ]]; then
      fail "$directory/MANIFEST holds a line that is not \"<sha256> <size> <name>\""
    fi
    [[ -f "$directory/$name" && ! -L "$directory/$name" ]] || fail "release file $name is missing"
    [[ "$(stat -c %s "$directory/$name")" == "$size" ]] || fail "release file $name is not $size bytes"
    [[ "$(sha256sum "$directory/$name" | cut -d ' ' -f 1)" == "$hash" ]] ||
      fail "release file $name does not match its SHA-256"
    listed["$name"]=yes
  done < "$directory/MANIFEST"

  for name in VERSION "${PROGRAMS[@]}"; do
    [[ -n "${listed[$name]:-}" ]] || fail "the MANIFEST in $directory does not list $name"
  done

  version="$(tr -d '[:space:]' < "$directory/VERSION")"
  [[ -n "$version" ]] || fail "$directory/VERSION is empty"
  for program in "${PROGRAMS[@]}"; do
    [[ -x "$directory/$program" ]] || fail "release program $program is not executable"
    # Also catches a program built for another kind of computer, which cannot run at all
    reported="$(timeout 5 "$directory/$program" --version)" || fail "$directory/$program --version failed"
    [[ "$reported" == "$version" ]] ||
      fail "$directory/$program reports version \"$reported\", the release says \"$version\""
  done
  note "$directory is a complete release, version $version"
}

install_factory_release() {
  local source="$1" new="$FACTORY_DIRECTORY.new" old="$FACTORY_DIRECTORY.old" name mode

  step "Installing the factory copy of the release in $FACTORY_DIRECTORY"
  verify_release "$source"

  rm -rf "$new" "$old"
  install -d -m 0755 "$INSTALL_DIRECTORY" "$new"
  while read -r _ _ name; do
    mode=0644
    if [[ " ${PROGRAMS[*]} " == *" $name "* ]]; then
      mode=0755
    fi
    install -m "$mode" "$source/$name" "$new/$name"
  done < "$source/MANIFEST"
  install -m 0644 "$source/MANIFEST" "$new/MANIFEST"
  if [[ -f "$source/DIGEST" ]]; then
    install -m 0644 "$source/DIGEST" "$new/DIGEST"
  else
    # A release built on a laptop came from no registry; the updater then sees any published release as new
    echo factory > "$new/DIGEST"
    note "the release has no DIGEST; wrote \"factory\""
  fi
  verify_release "$new"

  if [[ -d "$FACTORY_DIRECTORY" ]]; then
    mv "$FACTORY_DIRECTORY" "$old"
  fi
  mv "$new" "$FACTORY_DIRECTORY"
  rm -rf "$old"
  sync
}

create_service_user() {
  step "Creating the system user and group \"celestial\" that the app runs as"
  if getent group celestial > /dev/null; then
    note "group celestial exists"
  else
    groupadd --system celestial
    note "created group celestial"
  fi
  if getent passwd celestial > /dev/null; then
    note "user celestial exists"
  else
    useradd --system --gid celestial --no-create-home --home-dir /nonexistent \
      --shell /usr/sbin/nologin celestial
    note "created user celestial"
  fi
}

# Nothing on the Pi is changed before both things to install are known to be whole and able to run here.
check_inputs() {
  local release="$1" selector="$2" reported

  step "Checking the release and the selector before anything is changed"
  verify_release "$release"
  [[ -f "$selector" ]] || fail "$selector does not exist"
  reported="$(timeout 5 "$selector" --version)" || fail "$selector --version failed: is it built for this Pi?"
  note "$selector is a selector, version $reported"
}

install_frozen_programs() {
  local selector="$1" helper

  step "Installing the selector and its helper scripts in $INSTALL_DIRECTORY (never updated afterwards)"
  install -d -m 0755 "$INSTALL_DIRECTORY"
  install -m 0755 "$selector" "$INSTALL_DIRECTORY/selector"
  note "selector"
  for helper in "${HELPERS[@]}"; do
    install -m 0755 "$DEVICE_DIRECTORY/helpers/$helper" "$INSTALL_DIRECTORY/$helper"
    note "$helper"
  done
}

install_settings_file() {
  step "Creating $SETTINGS_FILE (only when there is none)"
  install -d -m 0755 "$(dirname "$SETTINGS_FILE")"
  if [[ -e "$SETTINGS_FILE" ]]; then
    note "$SETTINGS_FILE exists and is left as it is"
    return
  fi
  (
    umask 077
    cat > "$SETTINGS_FILE" << 'EOF'
# Settings of this device, fixed at provisioning. systemd reads this file (EnvironmentFile=) each time it
# starts the panel, the app or the updater. One KEY=VALUE a line; every key is optional and the value
# shown is the default.

# Where the updater looks for releases.
#CELESTIAL_UPDATE_IMAGE=ghcr.io/lahlan-h/celestial-melody
#CELESTIAL_UPDATE_CHANNEL=stable

# Only for testing failure paths against a registry on a laptop. Plain http is accepted only here.
#CELESTIAL_REGISTRY_URL=https://ghcr.io

# Extra flags for the panel program, for example the settings chosen in the hardware acceptance run.
#CELESTIAL_PANEL_ARGS=

# The name of the setup hotspot, 23 characters at most. Its password is random, made by the display, and shown
# only on the panel: in a QR code, and in letters for a phone that cannot scan.
#HOTSPOT_SSID=celestial-melody-setup

# The Spotify app the display logs in with, from developer.spotify.com. Without them there is no Spotify. The
# redirect is the HTTPS relay page (docs/spotify-callback), exactly as registered in the Spotify dashboard.
#SPOTIFY_CLIENT_ID=
#SPOTIFY_CLIENT_SECRET=
#SPOTIFY_REDIRECT_URI=
EOF
  )
  note "wrote $SETTINGS_FILE, mode 0600, with every key commented out"
}

install_units() {
  local unit
  step "Installing the systemd units in $UNIT_DIRECTORY"
  for unit in "$DEVICE_DIRECTORY"/units/*; do
    install -m 0644 "$unit" "$UNIT_DIRECTORY/$(basename "$unit")"
    note "$(basename "$unit")"
  done
  systemctl daemon-reload
}

# With the device named as well as the directory, mount does not consult /etc/fstab, so this does what it
# says whatever the fstab line holds.
remount_boot_partition() {
  mount -o "remount,$1" "$(findmnt -n -o SOURCE "$BOOT_DIRECTORY")" "$BOOT_DIRECTORY"
}

make_boot_partition_writable() {
  if ! mountpoint -q "$BOOT_DIRECTORY"; then
    return
  fi
  if findmnt -n -o OPTIONS "$BOOT_DIRECTORY" | tr ',' '\n' | grep -qx ro; then
    step "Making $BOOT_DIRECTORY writable while its files are changed"
    remount_boot_partition rw
    boot_made_writable=yes
  fi
}

restore_boot_partition() {
  if [[ "$boot_made_writable" == yes ]]; then
    step "Making $BOOT_DIRECTORY read-only again"
    remount_boot_partition ro
  fi
}

configure_kernel_command_line() {
  local line parameter

  step "Kernel command line ($BOOT_COMMAND_LINE): a CPU core kept free for the panel, full speed, repairs at boot"
  [[ -f "$BOOT_COMMAND_LINE" ]] || fail "$BOOT_COMMAND_LINE does not exist"
  [[ "$(grep -c . "$BOOT_COMMAND_LINE")" == 1 ]] || fail "$BOOT_COMMAND_LINE must hold exactly one line"
  line="$(grep . "$BOOT_COMMAND_LINE")"

  # isolcpus=3 keeps ordinary programs off the last core, where the matrix library pins its refresh thread.
  # fsck.repair=yes is in the stock command line; it makes the boot repair the root filesystem by itself.
  # cpufreq.default_governor is for a panel that starts before the governor can be set: the matrix library tries
  # once, and says nothing if it is too early. A kernel that does not know the parameter ignores it.
  for parameter in isolcpus=3 fsck.repair=yes cpufreq.default_governor=performance; do
    if [[ " $line " == *" $parameter "* ]]; then
      note "$parameter is already there"
    elif [[ " $line " == *" ${parameter%%=*}="* ]]; then
      fail "$BOOT_COMMAND_LINE sets ${parameter%%=*} to something other than $parameter; change it by hand"
    else
      line+=" $parameter"
      note "added $parameter"
    fi
  done

  keep_original "$BOOT_COMMAND_LINE"
  printf '%s\n' "$line" | replace_file "$BOOT_COMMAND_LINE"
}

configure_firmware() {
  local existing block

  step "Firmware settings ($BOOT_CONFIG): sound off, no graphics driver, Bluetooth off, crash log kept"
  [[ -f "$BOOT_CONFIG" ]] || fail "$BOOT_CONFIG does not exist"

  # The lines the stock file already holds are changed where they stand: an overlay that an earlier line
  # has loaded cannot be unloaded by a later one. The command substitution drops trailing blank lines, so
  # running this again does not grow the file.
  existing="$(sed -E \
    -e '/^# BEGIN celestial/,/^# END celestial/d' \
    -e 's/^[[:space:]]*dtparam=audio=on[[:space:]]*$/dtparam=audio=off/' \
    -e 's/^[[:space:]]*(dtoverlay=vc4-f?kms-v3d.*)$/#celestial# \1/' \
    "$BOOT_CONFIG")"

  block="# BEGIN celestial (written by device/provision.sh: change it there and run it again)"$'\n'"[all]"$'\n'
  if [[ -f "$BOOT_DIRECTORY/start_cd.elf" && -f "$BOOT_DIRECTORY/fixup_cd.dat" ]]; then
    block+="gpu_mem=16"$'\n'
  else
    # gpu_mem=16 makes the firmware load these two files; without them the Pi would not start
    note "start_cd.elf or fixup_cd.dat is missing from $BOOT_DIRECTORY: gpu_mem is NOT set"
    left_undone+=("gpu_mem=16 was not set: the cut-down firmware files are not in $BOOT_DIRECTORY")
  fi
  block+="dtoverlay=disable-bt"$'\n'
  block+="dtoverlay=ramoops,total-size=0x20000,console-size=0x10000"$'\n'
  block+="# END celestial"

  keep_original "$BOOT_CONFIG"
  printf '%s\n\n%s\n' "$existing" "$block" | replace_file "$BOOT_CONFIG"

  if grep -Eq '^[[:space:]]*dtparam=audio=on' "$BOOT_CONFIG"; then
    fail "$BOOT_CONFIG still switches the sound on; the panel cannot run with it"
  fi
}

blacklist_sound_module() {
  step "Keeping the Pi's sound module from loading (the matrix library exits while it is loaded)"
  echo "blacklist snd_bcm2835" | replace_file /etc/modprobe.d/blacklist-rgb-matrix.conf 0644
  if command -v update-initramfs > /dev/null; then
    # The early boot image carries its own copy of the blacklist
    note "running update-initramfs -u (about a minute on a Pi Zero 2 W)"
    update-initramfs -u
  else
    note "update-initramfs is not installed: the early boot image was NOT rebuilt"
    left_undone+=("update-initramfs was not found, so the sound module blacklist is not in the initramfs")
  fi
}

keep_cpu_governor() {
  local rule=60-ondemand-governor.rules
  step "Keeping Raspberry Pi OS from resetting the CPU governor the matrix library sets"
  if [[ ! -e "/usr/lib/udev/rules.d/$rule" ]]; then
    note "/usr/lib/udev/rules.d/$rule is not present; nothing to do"
    return
  fi
  # The library sets the governor to "performance" when the panel starts, which is now early in the
  # boot. This udev rule sets "ondemand" as each CPU is announced and could undo that seconds later.
  install -d -m 0755 /etc/udev/rules.d
  ln -sfn /dev/null "/etc/udev/rules.d/$rule"
  note "masked $rule with /etc/udev/rules.d/$rule -> /dev/null"
}

configure_wifi() {
  step "Switching Wi-Fi power saving off (a dozing radio is slow to answer a phone)"
  if [[ ! -d /etc/NetworkManager ]]; then
    note "NetworkManager is not installed: NOT done"
    left_undone+=("Wi-Fi power saving was not switched off: /etc/NetworkManager does not exist")
    return
  fi
  install -d -m 0755 /etc/NetworkManager/conf.d
  # 2 is NetworkManager's value for "disable"
  printf '[connection]\nwifi.powersave = 2\n' | replace_file /etc/NetworkManager/conf.d/wifi-powersave-off.conf 0644
}

# The app runs without privileges, and NetworkManager asks polkit whether it may do what the setup needs.
allow_app_to_set_up_wifi() {
  local rules=/etc/polkit-1/rules.d
  step "Letting the app set up the Wi-Fi (a polkit rule for user celestial)"
  if [[ ! -d "$rules" ]]; then
    note "polkit is not installed: NOT done"
    left_undone+=("the app cannot set up the Wi-Fi: $rules does not exist, so polkit is not installed")
    return
  fi
  # Named to come before the rules of the system: the first rule with an answer wins
  replace_file "$rules/10-celestial-wifi.rules" 0644 << 'EOF'
// Written by celestial-melody's device/provision.sh. The app starts and stops the setup hotspot, scans,
// joins the home network, and saves and deletes networks. Nothing else is granted.
polkit.addRule(function (action, subject) {
  var allowed = [
    "org.freedesktop.NetworkManager.network-control",
    "org.freedesktop.NetworkManager.wifi.scan",
    "org.freedesktop.NetworkManager.wifi.share.protected",
    "org.freedesktop.NetworkManager.settings.modify.system"
  ];
  if (subject.user === "celestial" && allowed.indexOf(action.id) !== -1) {
    return polkit.Result.YES;
  }
});
EOF
}

# The Imager's Wi-Fi arrives as a netplan file, from which NetworkManager's profile is made anew at every
# boot. The app can delete the profile but not the file, so a display that had been reset would remember its
# giver's Wi-Fi again at the next start. As a profile of NetworkManager's own it can be forgotten for good.
adopt_imager_wifi() {
  local file profile converted country adopted=/etc/NetworkManager/system-connections/celestial-melody-home.nmconnection
  local netplan_files=() profiles=()

  step "Making the Imager's Wi-Fi one that the display can forget"
  for file in /etc/netplan/*.yaml; do
    if [[ -f "$file" ]] && grep -Eq '^[[:space:]]*wifis:' "$file"; then
      netplan_files+=("$file")
    fi
  done
  if ((${#netplan_files[@]} == 0)); then
    note "netplan holds no Wi-Fi"
    return
  fi
  for profile in /run/NetworkManager/system-connections/netplan-*.nmconnection; do
    if [[ -f "$profile" ]] && grep -Eq '^type=(wifi|802-11-wireless)$' "$profile"; then
      profiles+=("$profile")
    fi
  done

  # Anything but the one network the Imager writes is left alone: a Pi without Wi-Fi is the worse outcome.
  # The new name matters: Raspberry Pi OS writes profiles named "netplan-..." back to /etc/netplan.
  if ((${#netplan_files[@]} != 1 || ${#profiles[@]} != 1)) || [[ -e "$adopted" ]] ||
    ! converted="$(nmcli --offline connection modify connection.id celestial-melody-home < "${profiles[0]}")"; then
    note "${#netplan_files[@]} netplan files with Wi-Fi, ${#profiles[@]} profiles made from them: NOT done"
    left_undone+=("the Wi-Fi in ${netplan_files[*]} stays there: a display that is reset remembers it at the next start")
    return
  fi

  # netplan also sets the radio's country, without which the channels and the power are the most cautious ones
  country="$(sed -nE 's/^[[:space:]]*regulatory-domain:[[:space:]]*"?([A-Z]{2})"?[[:space:]]*$/\1/p' "${netplan_files[0]}")"
  if [[ -n "$country" ]]; then
    echo "options cfg80211 ieee80211_regdom=$country" | replace_file /etc/modprobe.d/celestial-wifi-country.conf 0644
  fi
  printf '%s\n' "$converted" | replace_file "$adopted" 0600
  # The new profile is on the card before the old one goes
  sync
  rm "${netplan_files[0]}"
  note "removed ${netplan_files[0]}; the new profile is in use from the next start"
}

disable_bluetooth_services() {
  local unit
  step "Switching the Bluetooth services off (the radio itself is off in $BOOT_CONFIG)"
  for unit in bluetooth.service hciuart.service; do
    if unit_exists "$unit"; then
      systemctl disable --now "$unit"
      note "disabled $unit"
    else
      note "$unit is not installed"
    fi
  done
}

disable_cloud_init() {
  step "Switching cloud-init off now that it has applied the Imager's settings"
  if [[ ! -d /etc/cloud ]]; then
    note "cloud-init is not installed"
  elif [[ -e /etc/cloud/cloud-init.disabled ]]; then
    note "already off"
  elif [[ ! -e /var/lib/cloud/instance/boot-finished ]]; then
    fail "cloud-init has not finished its first run; wait a minute and run this again"
  else
    # It has nothing left to do and took 7.6 seconds of every boot on this Pi
    touch /etc/cloud/cloud-init.disabled
    note "created /etc/cloud/cloud-init.disabled"
  fi
}

mask_periodic_jobs() {
  local unit
  step "Masking periodic jobs that a frozen device does not need"
  for unit in "${MASKED_UNITS[@]}"; do
    if unit_exists "$unit"; then
      systemctl mask --now "$unit"
      note "masked $unit"
    else
      note "$unit is not present"
    fi
  done
  if unit_exists cron.service; then
    # Every cron job Debian ships defers to a systemd timer; cron itself still starts a shell every hour
    systemctl disable --now cron.service
    note "disabled cron.service"
  else
    note "cron.service is not present"
  fi
}

configure_journal_and_watchdog() {
  step "Keeping the journal in memory with a size limit, and the hardware watchdog at 15 seconds"
  install -d -m 0755 /etc/systemd/journald.conf.d /etc/systemd/system.conf.d
  printf '[Journal]\nStorage=volatile\nRuntimeMaxUse=16M\n' |
    replace_file /etc/systemd/journald.conf.d/90-celestial.conf 0644
  # The number in the name puts this after Raspberry Pi OS's own 40-rpi-enable-watchdog.conf (one minute).
  # 15 s is the longest the Pi's watchdog hardware counts by itself.
  printf '[Manager]\nRuntimeWatchdogSec=15s\n' |
    replace_file /etc/systemd/system.conf.d/90-celestial-watchdog.conf 0644
}

configure_fstab() {
  local data_line wanted

  step "/etc/fstab: $BOOT_DIRECTORY read-only, and the data filesystem at $DATA_MOUNT_POINT"
  # loop: the filesystem is a file on the root filesystem. nofail: the boot goes on without it.
  # x-systemd.requires: checked and repaired first (see units/celestial-data-check.service). errors=remount-ro:
  # after a filesystem error nothing more is written, and the check at the next boot repairs it.
  data_line="$DATA_IMAGE $DATA_MOUNT_POINT ext4"
  data_line+=" loop,noatime,nofail,errors=remount-ro,x-systemd.requires=celestial-data-check.service 0 0"

  if ! awk '$1 !~ /^#/ && $2 == "/boot/firmware"' /etc/fstab | grep -q .; then
    note "/etc/fstab has no line for $BOOT_DIRECTORY: it is NOT made read-only"
    left_undone+=("$BOOT_DIRECTORY was not made read-only: /etc/fstab has no line for it")
  fi

  wanted="$(awk -v data_line="$data_line" -v data_mount_point="$DATA_MOUNT_POINT" '
    $1 ~ /^#/ || NF < 4 { print; next }
    $2 == data_mount_point { next }
    $2 == "/boot/firmware" {
      read_only = 0
      count = split($4, options, ",")
      for (i = 1; i <= count; i++) if (options[i] == "ro") read_only = 1
      if (!read_only) $4 = $4 ",ro"
    }
    { print }
    END { print data_line }
  ' /etc/fstab)"

  keep_original /etc/fstab
  printf '%s\n' "$wanted" | replace_file /etc/fstab 0644
  systemctl daemon-reload
}

create_data_filesystem() {
  local available needed

  step "The data filesystem: $DATA_IMAGE, mounted at $DATA_MOUNT_POINT"
  install -d -m 0755 "$(dirname "$DATA_IMAGE")"

  if [[ -f "$DATA_IMAGE" ]]; then
    note "$DATA_IMAGE exists ($(($(stat -c %s "$DATA_IMAGE") / 1024 / 1024)) MiB) and is kept as it is"
  else
    # A gibibyte is left for the root filesystem beyond the image
    available="$(df --output=avail -B1 "$(dirname "$DATA_IMAGE")" | tail -n 1)"
    needed=$(((data_size_gib + 1) * 1024 * 1024 * 1024))
    if ((available < needed)); then
      fail "the root filesystem has $((available / 1024 / 1024)) MiB free; a $data_size_gib GiB image needs $((needed / 1024 / 1024)) MiB"
    fi
    note "preallocating $data_size_gib GiB"
    # Recorded so that an erase, years later, makes it the same size again
    echo "$((data_size_gib * 1024 * 1024 * 1024))" > "$DATA_SIZE_FILE"
    "$INSTALL_DIRECTORY/format-data" "$DATA_IMAGE.new"
    mv "$DATA_IMAGE.new" "$DATA_IMAGE"
  fi

  if mountpoint -q "$DATA_MOUNT_POINT"; then
    note "$DATA_MOUNT_POINT is mounted"
  else
    mkdir -p "$DATA_MOUNT_POINT"
    # With the directory immutable, nothing can write to the root filesystem by mistake when the mount
    # is missing: the write fails instead
    chattr +i "$DATA_MOUNT_POINT"
    note "made the directory under the mount immutable; mounting"
    systemctl start data.mount || fail "could not mount $DATA_MOUNT_POINT; see: journalctl -u data.mount -u celestial-data-check"
  fi

  install -d -o root -g root -m 0755 "$DATA_MOUNT_POINT/releases" "$DATA_MOUNT_POINT/state"
  install -d -o celestial -g celestial -m 0750 "$DATA_MOUNT_POINT/app"
  note "releases and state belong to root, app to celestial"
  df -h "$DATA_MOUNT_POINT" | sed 's/^/   /'
}

enable_units() {
  step "Enabling celestial-select.service, which starts the panel, the app and the updater at every boot"
  systemctl enable celestial-select.service
}

print_summary() {
  local item
  step "Timers that remain, for you to look over"
  systemctl list-timers --all --no-pager | sed 's/^/   /'

  if ((${#left_undone[@]} > 0)); then
    step "NOT DONE (read these)"
    for item in "${left_undone[@]}"; do
      note "$item"
    done
  fi

  step "Done. Restart the Pi now: sudo reboot"
  note "The kernel command line, the firmware settings, the journal and the watchdog only change at a restart."
  note "Then run device/acceptance/survey.sh and follow device/acceptance/README.md."
}

replace_factory_only() {
  install_factory_release "$1"
  step "Restarting the display from the factory copy"
  # The selector starts the factory copy whenever this marker exists. It is in /run, so after the next
  # restart of the Pi the selector goes back to whichever release its state names.
  install -d -m 0755 /run/celestial
  touch /run/celestial/force-factory
  systemctl reset-failed 'celestial-*'
  systemctl restart celestial-select.service
  note "now running: $(cat /run/celestial/select.json)"
}

main() {
  local arguments=() argument

  for argument in "$@"; do
    case "$argument" in
      --force) force=yes ;;
      --over-v0.2.3) over_first_build=yes ;;
      --factory-only) factory_only=yes ;;
      --data-size=*) data_size_gib="${argument#--data-size=}" ;;
      -*) usage ;;
      *) arguments+=("$argument") ;;
    esac
  done

  [[ "$(id -u)" == 0 ]] || fail "run this with sudo"
  if [[ "$over_first_build" == no ]]; then
    "$DEVICE_DIRECTORY/refuse-v0.2.3-card.sh" || exit 1
  fi

  if [[ "$factory_only" == yes ]]; then
    [[ ${#arguments[@]} == 1 ]] || usage
    replace_factory_only "${arguments[0]}"
    return
  fi

  [[ ${#arguments[@]} == 2 ]] || usage
  [[ "$data_size_gib" =~ ^[1-9][0-9]*$ ]] || fail "--data-size takes a whole number of GiB, at least 1"

  check_platform
  check_inputs "${arguments[0]}" "${arguments[1]}"
  create_service_user
  install_frozen_programs "${arguments[1]}"
  install_factory_release "${arguments[0]}"
  install_settings_file
  install_units

  make_boot_partition_writable
  configure_kernel_command_line
  configure_firmware
  blacklist_sound_module
  restore_boot_partition

  keep_cpu_governor
  configure_wifi
  allow_app_to_set_up_wifi
  adopt_imager_wifi
  disable_bluetooth_services
  disable_cloud_init
  mask_periodic_jobs
  configure_journal_and_watchdog

  configure_fstab
  create_data_filesystem
  enable_units
  print_summary
}

main "$@"
