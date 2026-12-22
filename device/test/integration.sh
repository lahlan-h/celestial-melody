#!/usr/bin/env bash
# The live checks of device/, run by run.sh inside a container whose first process is systemd 257.
#   integration.sh provision | units | acceptance | damage-repairable | after-repair | damage-gutted |
#                  after-gutted | damage-beyond-repair | unusable | after-erase
# Each phase prints one line per check and fails if any check did.
#
# The checks are bash kept in single quotes and evaluated when wanted (some are polled until true), so
# the linter sees neither the expansions inside them nor the variables only they read.
# shellcheck disable=SC2016,SC2034
#
# No pipefail: many checks end in `grep -q`, which stops reading at the first match, and the program
# feeding it would then count as failed whenever it had more to say.
set -u

CONTROL=/etc/celestial-test
SELECTOR_CALLS=/var/log/celestial-test-selector-calls
RELEASE_UNITS=(celestial-panel.service celestial-app.service celestial-updater.service)
NEEDED_PERMISSIONS="org.freedesktop.NetworkManager.network-control org.freedesktop.NetworkManager.settings.modify.system org.freedesktop.NetworkManager.wifi.scan org.freedesktop.NetworkManager.wifi.share.protected "
failures=0

# shellcheck source=device/acceptance/lib.sh
source /device/acceptance/lib.sh

# expect "<what should be true>" '<bash that is true when it is>'
expect() {
  if eval "$2"; then
    echo "  ok    $1"
  else
    echo "  FAIL  $1"
    failures=$((failures + 1))
  fi
}

# wait_until <seconds> "<what should become true>" '<bash that is true when it is>'
# Counted on the boot clock, like systemd's own timeouts: the wall clock of a virtual machine on a busy
# laptop jumps, and a wait measured on it can end before the 30 seconds of a watchdog have passed.
wait_until() {
  local deadline
  read_uptime
  deadline=$((UPTIME + $1))
  until eval "$3"; do
    read_uptime
    if ((UPTIME >= deadline)); then
      echo "  FAIL  $2 (not within $1 s)"
      failures=$((failures + 1))
      return
    fi
    sleep 0.5
  done
  echo "  ok    $2"
}

finish() {
  if ((failures > 0)); then
    echo "  $failures checks FAILED in phase $1"
    exit 1
  fi
}

main_process() {
  systemctl show --property=MainPID --value "celestial-$1.service"
}

command_line() {
  tr '\0' ' ' < "/proc/$(main_process "$1")/cmdline"
}

calls() {
  grep -c "^$1" "$SELECTOR_CALLS" 2> /dev/null || true
}

all_running() {
  local unit
  for unit in "${RELEASE_UNITS[@]}"; do
    [[ "$(systemctl is-active "$unit")" == active ]] || return 1
  done
}

# As the selector does it, except that this waits for the select unit
restart_generation_without_waiting() {
  systemctl reset-failed 'celestial-*'
  systemctl restart celestial-select.service
}

restart_generation() {
  restart_generation_without_waiting
  wait_until 30 "the panel, the app and the updater run after the generation restarted" all_running
}

prepare_fake_pi() {
  local name

  mkdir -p /boot/firmware /etc/cloud /var/lib/cloud/instance /etc/NetworkManager /usr/lib/udev/rules.d "$CONTROL"
  # A filesystem of its own, as on the Pi, so that it can be made read-only (gone at the container's restart)
  mount -t tmpfs tmpfs /boot/firmware
  # config.txt and cmdline.txt as Raspberry Pi OS Lite trixie ships them (the survey of the real Pi)
  cat > /boot/firmware/config.txt << 'EOF'
# For more options and information see
# http://rptl.io/configtxt

# Enable audio (loads snd_bcm2835)
dtparam=audio=on

camera_auto_detect=1
display_auto_detect=1
auto_initramfs=1

# Enable DRM VC4 V3D driver
dtoverlay=vc4-kms-v3d
max_framebuffers=2
disable_fw_kms_setup=1
arm_64bit=1
disable_overscan=1
arm_boost=1

[cm4]
otg_mode=1

[cm5]
dtoverlay=dwc2,dr_mode=host

[all]
enable_uart=1
EOF
  echo "console=serial0,115200 console=tty1 root=PARTUUID=3f73a583-02 rootfstype=ext4 fsck.repair=yes rootwait cfg80211.ieee80211_regdom=AU" \
    > /boot/firmware/cmdline.txt
  touch /boot/firmware/start_cd.elf /boot/firmware/fixup_cd.dat /var/lib/cloud/instance/boot-finished
  echo 'KERNEL=="cpu*", SUBSYSTEM=="cpu", ATTR{cpufreq/scaling_governor}="ondemand"' \
    > /usr/lib/udev/rules.d/60-ondemand-governor.rules
  # noauto: there is no such partition here, and the container must not wait for it at its next boot
  printf 'proc  /proc  proc  defaults  0  0\nPARTUUID=3f73a583-01  /boot/firmware  vfat  defaults,noauto  0  2\n' \
    > /etc/fstab
  printf '#!/bin/sh\necho "$*" >> /var/log/celestial-test-initramfs\n' > /usr/local/sbin/update-initramfs
  chmod 0755 /usr/local/sbin/update-initramfs

  # What cloud-init leaves of the Imager's Wi-Fi, and the profile netplan 1.1.2 makes from it at a boot
  mkdir -p /etc/netplan /run/NetworkManager/system-connections
  cat > /etc/netplan/50-cloud-init.yaml << 'EOF'
network:
  version: 2
  wifis:
    wlan0:
      dhcp4: true
      regulatory-domain: "AU"
      access-points:
        "Home: Net":
          password: "rightpassword"
EOF
  cat > '/run/NetworkManager/system-connections/netplan-wlan0-Home%3A%20Net.nmconnection' << 'EOF'
[connection]
id=netplan-wlan0-Home: Net
type=wifi
interface-name=wlan0

[ipv4]
method=auto

[wifi]
ssid=Home: Net
mode=infrastructure

[wifi-security]
key-mgmt=wpa-psk
psk=rightpassword
EOF
  chmod 0600 /etc/netplan/*.yaml /run/NetworkManager/system-connections/*

  mkdir -p /root/release
  install -m 0755 /device/test/stubs/app /device/test/stubs/panel /device/test/stubs/updater /root/release/
  echo "0.0.0-stub" > /root/release/VERSION
  for name in VERSION app panel updater; do
    echo "$(sha256sum "/root/release/$name" | cut -d ' ' -f 1) $(stat -c %s "/root/release/$name") $name"
  done > /root/release/MANIFEST
  install -m 0755 /device/test/stubs/selector /root/selector
}

# Leaves the given trace of v0.2.3's pi/setup.sh on the card, and checks that both scripts refuse it
expect_refusal_over() {
  local trace="$1"

  mkdir -p "$(dirname "$trace")"
  touch "$trace"
  expect "provision.sh refuses a card with $trace, even with --force" \
    '! /device/provision.sh --force /root/release /root/selector > /tmp/over.log 2>&1 && grep -qF "($trace is there)" /tmp/over.log'
  expect "and does not replace a factory copy there either" \
    '! /device/provision.sh --factory-only /root/release > /tmp/over.log 2>&1 && grep -qF "($trace is there)" /tmp/over.log'
  expect "install-release.sh refuses it before it copies anything" \
    '! /device/install-release.sh provision /root/release /root/selector > /tmp/over.log 2>&1 && grep -qF "($trace is there)" /tmp/over.log && [[ ! -e /root/celestial-install ]]'
  expect "in both its modes" \
    '! /device/install-release.sh factory /root/release > /tmp/over.log 2>&1 && grep -qF "($trace is there)" /tmp/over.log && [[ ! -e /root/celestial-install ]]'
  rm "$trace"
}

phase_provision() {
  local before inode boot_dot=/etc/systemd/system/celestial-melody-boot-dot.service

  prepare_fake_pi

  echo "-- provision.sh refuses what it should"
  expect "refuses a computer that is not a Pi, without --force" \
    '! /device/provision.sh /root/release /root/selector > /tmp/refused.log 2>&1'
  expect "and says why" 'grep -q "not a Raspberry Pi running Debian trixie arm64" /tmp/refused.log'
  cp -a /root/release /root/damaged-release
  echo "x" >> /root/damaged-release/panel
  expect "refuses a release whose file does not match its MANIFEST" \
    '! /device/provision.sh --force /root/damaged-release /root/selector > /tmp/damaged.log 2>&1'
  expect "and says which file" 'grep -q "release file panel is not" /tmp/damaged.log'

  echo "-- a card that is set up for v0.2.3 is refused"
  # install-release.sh's way to "the Pi", which is this container
  install -m 0755 /device/test/stubs/ssh /usr/local/bin/ssh
  printf '#!/bin/sh\nexec "$@"\n' > /usr/local/bin/sudo
  chmod 0755 /usr/local/bin/sudo
  expect_refusal_over "$boot_dot"
  expect_refusal_over /etc/systemd/system/celestial-melody-boot-light.service
  expect_refusal_over /var/lib/docker/volumes/celestial-melody_celestial-melody-data
  expect "the message names the README's section and the flag" \
    'grep -q "Going back to" /tmp/over.log && grep -q "device/README.md" /tmp/over.log && grep -q -- "--over-v0.2.3" /tmp/over.log'
  # What stops these two is the check that follows the guard, so they change nothing either
  touch "$boot_dot"
  expect "--over-v0.2.3 takes provision.sh past it" \
    '! /device/provision.sh --force --over-v0.2.3 /root/damaged-release /root/selector > /tmp/over.log 2>&1 && grep -q "release file panel is not" /tmp/over.log'
  expect "--over-v0.2.3 takes install-release.sh past it, on both computers" \
    '! /device/install-release.sh provision /root/release /root/selector --over-v0.2.3 > /tmp/over.log 2>&1 && grep -q "not a Raspberry Pi running Debian trixie arm64" /tmp/over.log'
  rm -r "$boot_dot" /root/celestial-install
  expect "a card without v0.2.3 is not refused by install-release.sh" \
    '! /device/install-release.sh provision /root/release /root/selector > /tmp/over.log 2>&1 && grep -q "not a Raspberry Pi running Debian trixie arm64" /tmp/over.log'
  rm -r /root/celestial-install

  expect "nothing has been changed by any of these" '[[ ! -e /usr/local/lib/celestial && ! -e /data ]] && ! getent passwd celestial > /dev/null'

  echo "-- first run of provision.sh"
  if /device/provision.sh --force --data-size=1 /root/release /root/selector > /tmp/provision-1.log 2>&1; then
    echo "  ok    provision.sh exits 0"
  else
    echo "  FAIL  provision.sh exits 0; its output:"
    cat /tmp/provision-1.log
    failures=$((failures + 1))
    finish provision
  fi

  expect "user and group celestial exist" 'getent passwd celestial > /dev/null && getent group celestial > /dev/null'
  expect "the selector and the five helpers are installed, executable" \
    '[[ -x /usr/local/lib/celestial/selector && -x /usr/local/lib/celestial/select-generation && -x /usr/local/lib/celestial/start-app && -x /usr/local/lib/celestial/unit-kept-failing && -x /usr/local/lib/celestial/check-data && -x /usr/local/lib/celestial/format-data ]]'
  expect "the factory copy holds the release and DIGEST says factory" \
    '[[ -x /usr/local/lib/celestial/factory/app && -x /usr/local/lib/celestial/factory/panel && -x /usr/local/lib/celestial/factory/updater && "$(cat /usr/local/lib/celestial/factory/DIGEST)" == factory ]]'
  expect "device.env is root's, mode 0600, with every key commented out" \
    '[[ "$(stat -c "%a %U" /etc/celestial/device.env)" == "600 root" ]] && ! grep -q "^[^#]" /etc/celestial/device.env && [[ "$(grep -Ec "^#(CELESTIAL|HOTSPOT|SPOTIFY)_[A-Z_]+=" /etc/celestial/device.env)" == 8 ]]'
  expect "the select unit is enabled" '[[ "$(systemctl is-enabled celestial-select.service)" == enabled ]]'

  expect "cmdline.txt is one line with isolcpus=3 and fsck.repair=yes, once each" \
    '[[ "$(wc -l < /boot/firmware/cmdline.txt)" == 1 && "$(grep -o "isolcpus=3" /boot/firmware/cmdline.txt | wc -l)" == 1 && "$(grep -o "fsck.repair=yes" /boot/firmware/cmdline.txt | wc -l)" == 1 ]]'
  expect "cmdline.txt asks once for the governor the panel needs" \
    '[[ "$(grep -ow "cpufreq.default_governor=performance" /boot/firmware/cmdline.txt | wc -l)" == 1 ]]'
  expect "config.txt: sound off" 'grep -qx "dtparam=audio=off" /boot/firmware/config.txt && ! grep -q "^dtparam=audio=on" /boot/firmware/config.txt'
  expect "config.txt: the graphics overlay is commented out" \
    'grep -qx "#celestial# dtoverlay=vc4-kms-v3d" /boot/firmware/config.txt && ! grep -q "^dtoverlay=vc4" /boot/firmware/config.txt'
  expect "config.txt: gpu_mem, Bluetooth off and ramoops in one [all] block" \
    '[[ "$(sed -n "/^# BEGIN celestial/,/^# END celestial/p" /boot/firmware/config.txt | grep -v "^#" | tr "\n" " ")" == "[all] gpu_mem=16 dtoverlay=disable-bt dtoverlay=ramoops,total-size=0x20000,console-size=0x10000 " ]]'
  expect "the originals of config.txt, cmdline.txt and fstab are kept" \
    'grep -q "^dtparam=audio=on" /boot/firmware/config.txt.before-celestial && ! grep -q isolcpus /boot/firmware/cmdline.txt.before-celestial && [[ -e /etc/fstab.before-celestial ]]'
  expect "the sound module is blacklisted and the initramfs was rebuilt" \
    '[[ "$(cat /etc/modprobe.d/blacklist-rgb-matrix.conf)" == "blacklist snd_bcm2835" && "$(cat /var/log/celestial-test-initramfs)" == "-u" ]]'
  expect "the governor udev rule is masked" '[[ "$(readlink /etc/udev/rules.d/60-ondemand-governor.rules)" == /dev/null ]]'
  expect "Wi-Fi power saving is off" 'grep -qx "wifi.powersave = 2" /etc/NetworkManager/conf.d/wifi-powersave-off.conf'
  expect "the Imager's Wi-Fi is NetworkManager's own profile, private, and gone from netplan" \
    'file=/etc/NetworkManager/system-connections/celestial-melody-home.nmconnection; [[ "$(stat -c "%a %U" "$file")" == "600 root" ]] && grep -qx "id=celestial-melody-home" "$file" && grep -qx "ssid=Home: Net" "$file" && grep -qx "psk=rightpassword" "$file" && [[ ! -e /etc/netplan/50-cloud-init.yaml ]]'
  expect "the radio keeps its country" 'grep -qx "options cfg80211 ieee80211_regdom=AU" /etc/modprobe.d/celestial-wifi-country.conf'
  expect "cloud-init is off" '[[ -e /etc/cloud/cloud-init.disabled ]]'
  expect "the apt timers are masked" \
    '[[ "$(systemctl is-enabled apt-daily.timer apt-daily-upgrade.timer dpkg-db-backup.timer fstrim.timer e2scrub_all.timer | sort -u)" == masked ]]'
  expect "a timer that is not installed is reported, not an error" 'grep -q "logrotate.timer is not present" /tmp/provision-1.log'
  expect "journald: volatile, 16M" 'grep -qx "Storage=volatile" /etc/systemd/journald.conf.d/90-celestial.conf && grep -qx "RuntimeMaxUse=16M" /etc/systemd/journald.conf.d/90-celestial.conf'
  expect "watchdog: 15 s" 'grep -qx "RuntimeWatchdogSec=15s" /etc/systemd/system.conf.d/90-celestial-watchdog.conf'
  expect "fstab: /boot/firmware is read-only" \
    'awk "\$2 == \"/boot/firmware\" { print \$4 }" /etc/fstab | grep -qx "defaults,noauto,ro"'
  expect "fstab: one line for /data, with the check unit required" \
    '[[ "$(awk "\$2 == \"/data\"" /etc/fstab)" == "/var/lib/celestial/data.img /data ext4 loop,noatime,nofail,errors=remount-ro,x-systemd.requires=celestial-data-check.service 0 0" ]]'

  expect "the image is 1 GiB, root's, mode 0600, and fully allocated" \
    '[[ "$(stat -c "%s %a %U" /var/lib/celestial/data.img)" == "1073741824 600 root" ]] && (($(du -k /var/lib/celestial/data.img | cut -f 1) >= 1048576))'
  expect "/data is mounted from the image through data.mount" \
    'mountpoint -q /data && [[ "$(systemctl is-active data.mount)" == active && "$(systemctl is-active celestial-data-check.service)" == active ]]'
  expect "/data is mounted noatime, errors=remount-ro" 'findmnt -n -o OPTIONS /data | grep -q noatime && findmnt -n -o OPTIONS /data | grep -q errors=remount-ro'
  expect "releases and state are root's 0755, app is celestial's 0750" \
    '[[ "$(stat -c "%U:%G %a" /data/releases /data/state /data/app | tr "\n" " ")" == "root:root 755 root:root 755 celestial:celestial 750 " ]]'
  expect "256 MiB of the filesystem is reserved for root" \
    '[[ "$(dumpe2fs -h /var/lib/celestial/data.img 2> /dev/null | sed -n "s/^Reserved block count: *//p")" == 65536 ]]'
  mkdir -p /mnt/root-view && mount --bind / /mnt/root-view
  expect "the directory under the mount is immutable" 'lsattr -d /mnt/root-view/data | cut -d " " -f 1 | grep -q i'
  umount /mnt/root-view

  echo "-- when the app has filled /data, root still has room for an update"
  runuser -u celestial -- dd if=/dev/zero of=/data/app/fill bs=1M status=none 2> /dev/null
  expect "user celestial is stopped by a full disk" '! runuser -u celestial -- dd if=/dev/zero of=/data/app/more bs=1M count=1 status=none 2> /dev/null'
  expect "root can still write 150 MB (the updater's minimum) and the state file" \
    'dd if=/dev/zero of=/data/releases/room bs=1M count=150 status=none && echo "{}" > /data/state/release.json'
  rm -f /data/app/fill /data/app/more /data/releases/room /data/state/release.json

  echo "-- second run of provision.sh changes nothing"
  runuser -u celestial -- touch /data/app/marker
  before="$(sha256sum /boot/firmware/config.txt /boot/firmware/cmdline.txt /etc/fstab /etc/celestial/device.env)"
  inode="$(stat -c %i /var/lib/celestial/data.img)"
  # What the fstab line written by the first run does at the restart of a real Pi
  mount -o remount,ro tmpfs /boot/firmware
  expect "provision.sh exits 0 again" '/device/provision.sh --force --data-size=1 /root/release /root/selector > /tmp/provision-2.log 2>&1'
  expect "config.txt, cmdline.txt, fstab and device.env are byte for byte the same" \
    '[[ "$(sha256sum /boot/firmware/config.txt /boot/firmware/cmdline.txt /etc/fstab /etc/celestial/device.env)" == "$before" ]]'
  expect "the data image was not recreated and its content is still there" \
    '[[ "$(stat -c %i /var/lib/celestial/data.img)" == "$inode" && -e /data/app/marker ]]'
  expect "the boot partition was made writable for the run and is read-only again" \
    'grep -q "Making /boot/firmware writable" /tmp/provision-2.log && findmnt -n -o OPTIONS /boot/firmware | tr "," "\n" | grep -qx ro && [[ "$(wc -l < /var/log/celestial-test-initramfs)" == 2 ]]'
  expect "the second run says so" 'grep -q "exists (1024 MiB) and is kept as it is" /tmp/provision-2.log && grep -q "isolcpus=3 is already there" /tmp/provision-2.log'
  rm -f /data/app/marker

  finish provision
}

# One of the panel unit's durations, which systemctl prints as for example "2min"
microseconds() {
  systemd-analyze timespan "$(systemctl show --property="$1" --value celestial-panel.service)" | sed -n 's/^ *[^ ]*s: //p'
}

phase_units() {
  local panel app updater selects fallbacks deadlines

  echo "-- after the boot"
  wait_until 30 "the panel, the app and the updater run" all_running
  expect "/data was checked and mounted at boot" \
    '[[ "$(systemctl is-active celestial-data-check.service data.mount | tr "\n" " ")" == "active active " ]]'
  expect "the selector chose once" '[[ "$(calls select)" == 1 ]]'
  expect "current points at the factory copy and select.json says data is usable" \
    '[[ "$(readlink /run/celestial/current)" == /usr/local/lib/celestial/factory ]] && grep -q "\"data_usable\": true" /run/celestial/select.json'
  expect "the app was started with --data=/data/app" '[[ "$(command_line app)" == *"--data=/data/app"* ]]'
  expect "the app runs as celestial and holds port 80" \
    '[[ "$(ps -o user= -p "$(main_process app)")" == celestial ]] && fetch_status && read_number late_ticks && [[ "$NUMBER" == 2 ]]'
  expect "the app sees the system read-only, and its two directories writable" \
    '! nsenter --target "$(main_process app)" --mount -- touch /usr/local/probe 2> /dev/null && nsenter --target "$(main_process app)" --mount -- sh -c "touch /data/app/probe /run/celestial/volatile/probe && rm /data/app/probe /run/celestial/volatile/probe"'
  expect "the panel cannot be chosen by the OOM killer, may lock memory, and has 1 MiB stacks" \
    '[[ "$(cat "/proc/$(main_process panel)/oom_score_adj")" == -1000 ]] && grep -q "^Max locked memory *unlimited" "/proc/$(main_process panel)/limits" && grep -q "^Max stack size *1048576 " "/proc/$(main_process panel)/limits"'
  # As the app runs nmcli: in the unit's own view of the system, without a login session
  expect "NetworkManager lets the app do what setup needs and nothing else" \
    '[[ "$(nsenter --target "$(main_process app)" --mount -- runuser -u celestial -- nmcli -t general permissions | grep ":yes$" | cut -d : -f 1 | sort | tr "\n" " ")" == "$NEEDED_PERMISSIONS" ]]'
  expect "NetworkManager grants another service user nothing" \
    '! runuser -u nobody -- nmcli -t general permissions | grep -q ":yes$"'
  expect "the app can save and delete a network, and nobody else can" \
    'nsenter --target "$(main_process app)" --mount -- runuser -u celestial -- nmcli connection add type wifi con-name probe ssid probe > /dev/null && ! runuser -u nobody -- nmcli connection delete probe 2> /dev/null && nsenter --target "$(main_process app)" --mount -- runuser -u celestial -- nmcli connection delete probe > /dev/null'
  expect "the deadline timer is armed with about three minutes to go" \
    'systemctl list-timers celestial-deadline.timer --no-legend | grep -E -q " (2min [0-9]+s|3min) "'
  echo "        (monotonic start times, microseconds: select $(systemctl show -p ActiveEnterTimestampMonotonic --value celestial-select.service)," \
    "panel $(systemctl show -p ActiveEnterTimestampMonotonic --value celestial-panel.service)," \
    "sysinit.target $(systemctl show -p ActiveEnterTimestampMonotonic --value sysinit.target)," \
    "multi-user.target $(systemctl show -p ActiveEnterTimestampMonotonic --value multi-user.target))"

  echo "-- a restart of the app leaves the panel alone"
  panel="$(main_process panel)" app="$(main_process app)" selects="$(calls select)"
  systemctl restart celestial-app.service
  expect "systemctl restart: new app, same panel" '[[ "$(main_process app)" != "$app" && "$(main_process panel)" == "$panel" ]]'
  app="$(main_process app)"
  kill -KILL "$app"
  wait_until 15 "a killed app comes back by itself" '[[ "$(systemctl is-active celestial-app.service)" == active && "$(main_process app)" != "$app" ]]'
  expect "still the same panel, and no new generation" '[[ "$(main_process panel)" == "$panel" && "$(calls select)" == "$selects" ]]'

  echo "-- a new generation restarts all three and re-arms the deadline"
  panel="$(main_process panel)" app="$(main_process app)" updater="$(main_process updater)"
  sleep 3
  restart_generation
  expect "all three are new processes and the selector chose again" \
    '[[ "$(main_process panel)" != "$panel" && "$(main_process app)" != "$app" && "$(main_process updater)" != "$updater" && "$(calls select)" == $((selects + 1)) ]]'
  expect "the deadline timer counts from this generation" \
    'systemctl list-timers celestial-deadline.timer --no-legend | grep -E -q " (2min 5[5-9]s|3min) "'

  echo "-- an app that crashes at every start reaches the start limit, and only then the fallback runs"
  fallbacks="$(calls fallback)"
  touch "$CONTROL/app-crashes"
  kill -KILL "$(main_process app)"
  sleep 5
  expect "after the first failed starts the fallback has NOT run" '[[ "$(calls fallback)" == "$fallbacks" ]]'
  wait_until 40 "at the start limit the fallback runs" '(($(calls fallback) > fallbacks))'
  rm "$CONTROL/app-crashes"
  expect "it was called as: selector fallback celestial-app.service" '[[ "$(grep "^fallback" "$SELECTOR_CALLS" | tail -n 1)" == "fallback celestial-app.service" ]]'
  wait_until 60 "the generation the selector restarted runs" all_running
  expect "no celestial unit is left failed" '[[ -z "$(systemctl list-units --failed --no-legend "celestial-*")" ]]'

  echo "-- a unit that stops badly as a generation makes way for the next is not blamed on the next"
  touch "$CONTROL/panel-stops-badly"
  restart_generation
  fallbacks="$(calls fallback)"
  restart_generation
  wait_until 15 "systemd started the fallback unit for it" \
    'journalctl -u "celestial-fallback@*" --no-pager | grep -q "celestial-panel.service failed while it was being restarted"'
  expect "but the selector was not asked to fall back" '[[ "$(calls fallback)" == "$fallbacks" ]]'
  rm "$CONTROL/panel-stops-badly"
  restart_generation

  echo "-- when the selector's select fails, the factory copy starts by fixed path"
  touch "$CONTROL/select-fails"
  restart_generation
  expect "select.json is the wrapper's: factory, data not usable, with the reason" \
    'grep -q "\"slot\":\"factory\"" /run/celestial/select.json && grep -q "\"data_usable\":false" /run/celestial/select.json && grep -q "the selector failed" /run/celestial/select.json'
  expect "current points at the factory copy" '[[ "$(readlink /run/celestial/current)" == /usr/local/lib/celestial/factory ]]'
  expect "the app was started with the directory in /run, which is celestial's" \
    '[[ "$(command_line app)" == *"--data=/run/celestial/volatile"* && "$(stat -c "%U %a" /run/celestial/volatile)" == "celestial 750" ]]'
  rm "$CONTROL/select-fails"
  restart_generation
  expect "with the selector working again the app is back on /data/app" '[[ "$(command_line app)" == *"--data=/data/app"* ]]'

  echo "-- when the selector's fallback fails too, the unit is still started again (after 30 s), and only the unit"
  selects="$(calls select)" fallbacks="$(calls fallback)" app="$(main_process app)" updater="$(main_process updater)"
  touch "$CONTROL/fallback-fails" "$CONTROL/panel-crashes"
  kill -KILL "$(main_process panel)"
  wait_until 40 "the panel reaches its start limit and the fallback is called for it" \
    '[[ "$(grep "^fallback" "$SELECTOR_CALLS" | tail -n +$((fallbacks + 1)) | head -n 1)" == "fallback celestial-panel.service" ]]'
  expect "the app ran on undisturbed while the panel failed" '[[ "$(main_process app)" == "$app" ]]'
  rm "$CONTROL/panel-crashes"
  wait_until 60 "the panel runs again although the selector could not start it" all_running
  expect "the updater, which may be in the middle of an install, was left alone" \
    '[[ "$(main_process updater)" == "$updater" && "$(calls select)" == "$selects" ]]'
  rm "$CONTROL/fallback-fails"
  expect "no celestial unit is left failed" '[[ -z "$(systemctl list-units --failed --no-legend "celestial-*")" ]]'

  echo "-- an app that stops feeding the watchdog is killed and started again"
  panel="$(main_process panel)" app="$(main_process app)"
  touch "$CONTROL/app-freezes"
  wait_until 90 "the frozen app is replaced" '[[ "$(main_process app)" != "$app" && "$(main_process app)" != 0 ]]'
  rm "$CONTROL/app-freezes"
  expect "systemd says it was the watchdog" 'journalctl -u celestial-app.service --no-pager | grep -q "Watchdog timeout"'
  expect "the panel was not touched" '[[ "$(main_process panel)" == "$panel" ]]'
  wait_until 30 "the app runs again" all_running

  echo "-- a panel that hangs is killed and started again, and the app is not"
  panel="$(main_process panel)" app="$(main_process app)" fallbacks="$(calls fallback)"
  kill -STOP "$panel"
  wait_until 25 "the hung panel is replaced" '[[ "$(main_process panel)" != "$panel" && "$(main_process panel)" != 0 ]]'
  expect "systemd says it was the watchdog" 'journalctl -u celestial-panel.service --no-pager | grep -q "Watchdog timeout"'
  expect "the app was not touched, and the selector was not asked to fall back" \
    '[[ "$(main_process app)" == "$app" && "$(calls fallback)" == "$fallbacks" ]]'
  expect "a panel that hangs at every start stays clear of its start limit" \
    '(($(microseconds WatchdogUSec) * $(systemctl show -p StartLimitBurst --value celestial-panel.service) > $(microseconds StartLimitIntervalUSec) * 12 / 10))'

  echo "-- a panel that is dead from the start costs neither the dashboard nor the release (takes 100 s)"
  fallbacks="$(calls fallback)"
  touch "$CONTROL/panel-is-dead"
  restart_generation_without_waiting
  wait_until 50 "the app runs without the panel" '[[ "$(systemctl is-active celestial-app.service)" == active ]]'
  app="$(main_process app)"
  # Past the unit's TimeoutStartSec=, at which systemd stops an app that is still starting
  sleep 60
  expect "it is still the same app, and the selector was not asked to fall back" \
    '[[ "$(main_process app)" == "$app" && "$(systemctl is-active celestial-app.service)" == active && "$(calls fallback)" == "$fallbacks" ]]'
  expect "the panel is still being tried" '(($(systemctl show --property=NRestarts --value celestial-panel.service) >= 3))'
  rm "$CONTROL/panel-is-dead"
  restart_generation

  echo "-- the deadline fires once per generation (timer shortened to 4 s for this check)"
  mkdir -p /run/systemd/system/celestial-deadline.timer.d
  printf '[Timer]\nOnActiveSec=\nOnActiveSec=4\n' > /run/systemd/system/celestial-deadline.timer.d/test.conf
  systemctl daemon-reload
  deadlines="$(calls deadline)"
  restart_generation
  sleep 8
  expect "selector deadline ran once" '[[ "$(calls deadline)" == $((deadlines + 1)) ]]'
  expect "the timer that has fired still counts as active, so the next restart reaches it" \
    '[[ "$(systemctl show --property=ActiveState --value celestial-deadline.timer)" == active && "$(systemctl show --property=SubState --value celestial-deadline.timer)" == elapsed ]]'
  restart_generation
  sleep 8
  expect "and once more for the next generation" '[[ "$(calls deadline)" == $((deadlines + 2)) ]]'
  rm -r /run/systemd/system/celestial-deadline.timer.d
  systemctl daemon-reload
  restart_generation

  echo "-- without /data the display still starts, and nothing is written under the mount point"
  systemctl stop data.mount
  expect "a write to the unmounted /data fails" '! touch /data/probe 2> /dev/null'
  restart_generation
  expect "select.json says data is not usable and the app got the directory in /run" \
    'grep -q "\"data_usable\": false" /run/celestial/select.json && [[ "$(command_line app)" == *"--data=/run/celestial/volatile"* ]]'
  expect "a new generation did not mount /data again" '! mountpoint -q /data'
  systemctl start data.mount
  restart_generation
  expect "with /data back the app is on /data/app" '[[ "$(command_line app)" == *"--data=/data/app"* ]]'

  finish units
}

# The last changes the scripts asked the stand-in app for
changes() {
  journalctl --unit=celestial-app.service --no-pager --output=cat | sed -n 's/^changed: //p' | tail -n "$1" | tr '\n' ';'
}

phase_acceptance() {
  local fallbacks output samples disk soaks

  echo "-- the acceptance scripts against the stand-in app"
  output="$(bash /device/acceptance/loads.sh quiet 3 2>&1)"
  expect "loads.sh quiet adds up the panel's reports" 'grep -E -q "^panel: samples=[2-4] unanswered=0 ticks=[0-9]+ frames_shown=[0-9]+ late_ticks=[4-8] worst_overrun_us=1250 longest_repeat_run=1 major_faults=\+0 .* seconds_under_95_percent=0$" <<< "$output"'
  expect "and says what the panel's second thread and the app took of a core, and the memory" \
    'grep -E -q "^cost: refresh_thread=([5-9]|[1-9][0-9])\.[0-9]% panel_other=[0-9.]+% app=[0-9.]+% updater=[0-9.]+% .* app_peak_memory_kb=[0-9]{4,} least_memory_available_kb=[0-9]{5,} " <<< "$output"'
  touch "$CONTROL/app-stutters"
  output="$(bash /device/acceptance/loads.sh quiet 3 2>&1)"
  expect "it counts the seconds in which a new release would look bad" 'grep -E -q "^panel: .* seconds_under_95_percent=[2-4]$" <<< "$output"'
  rm "$CONTROL/app-stutters"
  output="$( (sleep 2; systemctl restart celestial-app.service) & bash /device/acceptance/loads.sh quiet 6 2>&1; wait)"
  expect "a program that is started again meanwhile is said to be, instead of a nonsense number" \
    'grep -E -q "^cost: refresh_thread=[0-9.]+% panel_other=[0-9.]+% app=restarted " <<< "$output"'
  output="$(bash /device/acceptance/loads.sh spawn 3 2>&1)"
  expect "loads.sh spawn starts processes and reports how many" 'grep -E -q "^spawn: started [0-9]{3,} processes" <<< "$output" && grep -q "^panel: samples=" <<< "$output"'
  expect "loads.sh without a URL for wifi is a usage error" '! bash /device/acceptance/loads.sh wifi 3 > /dev/null 2>&1'

  # The container's own disk stands in for the SD card
  disk="$(awk '$3 ~ /^(vd[a-z]|sd[a-z]|nvme[0-9]+n[0-9]+)$/ { print $3; exit }' /proc/diskstats)"
  output="$(DISK="$disk" bash /device/acceptance/soak.sh 1 --show=white:100 2> /dev/null)"
  samples="$(sed '/^$/,$d' <<< "$output")"
  expect "soak.sh 1 prints a header and two samples of 17 fields" \
    '[[ "$(wc -l <<< "$samples")" == 3 && "$(awk -F , "{ print NF }" <<< "$samples" | sort -u)" == 17 ]]'
  expect "the samples hold the panel's numbers" 'grep -E -q "^1,[0-9]+,[0-9T:-]+,ok,30,29,2,1250,1900,1,7,48312,100," <<< "$samples"'
  expect "at the end it says what was written to the disk, and its verdicts" \
    'grep -E -q "^written to $disk: [0-9]+ KiB, which is [0-9]+ KiB an hour" <<< "$output" && grep -q "^good  the app answered every sample: 0 " <<< "$output" && grep -q "^good  nothing was restarted" <<< "$output" && grep -q "^=== 0 BAD" <<< "$output"'
  expect "it showed the picture it was asked for, and then what was there before" \
    '[[ "$(changes 2)" == "{\"scene\": \"white\", \"brightness\": 100};{\"scene\": \"\", \"brightness\": 60};" ]]'
  output="$(timeout --signal=INT 5 bash /device/acceptance/soak.sh 60 2> /dev/null)"
  expect "ended early with Ctrl-C it still says all that" 'grep -q "^=== at the end, after 0 min" <<< "$output" && grep -q "^=== [0-9] BAD" <<< "$output"'
  systemctl stop celestial-app.service
  output="$(timeout --signal=INT 5 bash /device/acceptance/soak.sh 1 2> /dev/null)"
  systemctl start celestial-app.service
  expect "with the app stopped a sample says so, keeps its 17 fields, and the verdict is BAD" \
    'grep -q ",no answer," <<< "$output" && [[ "$(sed -n 2p <<< "$output" | awk -F , "{ print NF }")" == 17 ]] && grep -q "^BAD   the app answered every sample" <<< "$output"'
  expect "soak.sh refuses an option it does not know" '! bash /device/acceptance/soak.sh 1 --shw=white > /dev/null 2>&1'

  # Ctrl-C four times, as from a terminal: to everything that runs there. (What a script starts in the background
  # ignores it unless told otherwise.)
  setsid env --default-signal=INT bash /device/acceptance/soaks.sh > /tmp/soaks.log 2>&1 &
  soaks=$!
  for _ in 1 2 3 4; do
    sleep 4
    kill -INT -- "-$soaks"
    sleep 4
  done
  wait_until 20 "soaks.sh ends once its four runs have" '! kill -0 "$soaks" 2> /dev/null'
  output="$(cat /tmp/soaks.log)"
  expect "each run was announced and ended with its own verdicts, though each was ended with Ctrl-C" \
    '[[ "$(grep -c "^=== RUN [1-4] of 4: " <<< "$output")" == 4 && "$(grep -c "^=== at the end, after 0 min" <<< "$output")" == 4 && "$(grep -c "^=== [0-9]* BAD" <<< "$output")" == 4 ]] && grep -q "^=== ALL RUNS DONE" <<< "$output"'
  expect "they showed the usual pictures, the brightest one and the usual again, and put back what was there" \
    '[[ "$(changes 6)" == "{\"scene\": \"\", \"brightness\": 60};{\"scene\": \"\", \"brightness\": 60};{\"scene\": \"white\", \"brightness\": 100};{\"scene\": \"\", \"brightness\": 60};{\"scene\": \"\", \"brightness\": 60};{\"scene\": \"\", \"brightness\": 60};" ]]'

  output="$(yes y | SECONDS_EACH=2 bash /device/acceptance/look.sh 2>&1)"
  expect "look.sh shows its five pictures, judges each, and puts back what was there" \
    '[[ "$(changes 6)" == "{\"scene\": \"bars\", \"brightness\": 60};"*"{\"scene\": \"\", \"brightness\": 60};" && "$(grep -c "^good  .* looks right: y" <<< "$output")" == 5 && "$(grep -c "^good  .* ran smoothly" <<< "$output")" == 5 ]]'
  output="$(printf 'y\nn rows flicker\ny\ny\ny\n' | SECONDS_EACH=2 bash /device/acceptance/look.sh 2>&1)"
  expect "a picture that is not right is a BAD with the words typed" 'grep -q "^BAD   grey:60 looks right: n rows flicker" <<< "$output"'

  fallbacks="$(calls fallback)"
  output="$(bash /device/acceptance/faults.sh panel 2>&1)"
  expect "faults.sh panel sees the hung panel replaced and the app left alone" \
    'grep -E -q "^good  the picture is back within about 20 s of the panel hanging: 1[0-9] s" <<< "$output" && grep -q "^=== 0 BAD" <<< "$output" && grep -q "Watchdog timeout" <<< "$output"'
  output="$(bash /device/acceptance/faults.sh app 2>&1)"
  expect "faults.sh app sees the app come back beside the same panel" 'grep -q "^good  the app is back" <<< "$output" && grep -q "^=== 0 BAD" <<< "$output"'
  output="$(bash /device/acceptance/faults.sh dark 2>&1)"
  expect "faults.sh dark finds it dark throughout and lit again afterwards" \
    'grep -q "^good  switched off, the panel stops refreshing" <<< "$output" && grep -q "^=== 0 BAD" <<< "$output" && [[ ! -e /run/celestial/volatile/is-off ]]'
  bash /device/acceptance/faults.sh dark > /tmp/faults.log 2>&1
  expect "it ends without an error of its own" '[[ $? == 0 ]] && ! grep -Eq "unbound|line [0-9]+:" /tmp/faults.log && [[ "$(tail -n 1 /tmp/faults.log)" == "=== 0 BAD" ]]'
  touch /run/celestial/volatile/is-off
  bash /device/acceptance/faults.sh dark > /tmp/faults.log 2>&1
  expect "a display that was off before is off again afterwards" '[[ -e /run/celestial/volatile/is-off ]]'
  rm -f /run/celestial/volatile/is-off
  touch "$CONTROL/app-lights-up"
  output="$(bash /device/acceptance/faults.sh dark 2>&1)"
  rm "$CONTROL/app-lights-up"
  expect "and notices an app that lights the panel when it restarts in the dark" \
    'grep -q "^BAD   an app that restarts in the dark does not light the panel" <<< "$output"'
  expect "none of this made the selector fall back" '[[ "$(calls fallback)" == "$fallbacks" ]] && all_running'

  fallbacks="$(calls fallback)"
  output="$(bash /device/acceptance/cycle.sh 6 2>&1)"
  expect "cycle.sh 6 restarts panel and app six times without a failure" 'grep -q "^=== done: 6 cycles, 0 failures" <<< "$output"'
  expect "six restarts in a minute did not trip the app's start limit" '[[ "$(calls fallback)" == "$fallbacks" ]] && all_running'

  output="$(printf '4\n9\n2\n' | bash /device/acceptance/blind.sh panel 1 2 \
    "--refresh-hz=150 --refreshes-per-frame=5" "--refresh-hz=120 --refreshes-per-frame=4" 2>&1)"
  expect "blind.sh panel says nothing about the settings until every trial is rated" \
    '[[ "$(sed "/^=== what each trial was/q" <<< "$output" | grep -c refresh-hz)" == 0 ]]'
  expect "then names each trial's setting beside its rating and the panel's numbers (a rating of 9 is asked again)" \
    '[[ "$(grep -E -c "^trial [12] \| --refresh-hz=(150 --refreshes-per-frame=5|120 --refreshes-per-frame=4) \| rating [42] \| panel: samples=" <<< "$output")" == 2 && "$(grep -c "refresh-hz=150" <<< "$output")" == 1 ]]'
  expect "the panel was started with each setting, and afterwards with none" \
    '[[ "$(tail -n 3 /var/log/celestial-test-panel-starts | sort | tr "\n" ";")" == "started with: ;started with: --refresh-hz=120 --refreshes-per-frame=4;started with: --refresh-hz=150 --refreshes-per-frame=5;" && ! -e /run/systemd/system/celestial-panel.service.d ]]'
  output="$(printf '4\n4\n4\n4\n' | bash /device/acceptance/blind.sh --pictures=grey,white:100 panel 1 1 "" "--busy-wait" 2>&1)"
  expect "with pictures named it goes through them and puts back what was there" \
    '[[ "$(grep -E -c "^trial [12] \| grey, " <<< "$output")" == 2 && "$(grep -E -c "^trial [34] \| white:100, " <<< "$output")" == 2 && "$(changes 3)" == "{\"scene\": \"grey\"};{\"scene\": \"white\", \"brightness\": 100};{\"scene\": \"\", \"brightness\": 60};" ]]'
  expect "all three still run" all_running

  sed -i 's/^#CELESTIAL_PANEL_ARGS=$/CELESTIAL_PANEL_ARGS=--refresh-hz=120 --refreshes-per-frame=4/' /etc/celestial/device.env
  systemctl restart celestial-panel.service
  output="$(timeout 120 bash /device/acceptance/survey.sh 2>&1)"
  expect "survey.sh names the panel's flags that are in force" \
    'grep -q "^note  chosen in stage 2, the panel.s flags: --refresh-hz=120 --refreshes-per-frame=4$" <<< "$output" && grep -q "^note  chosen on the way: threadirqs off, the clock written as the system does$" <<< "$output"'
  sed -i 's/^CELESTIAL_PANEL_ARGS=.*/#CELESTIAL_PANEL_ARGS=/' /etc/celestial/device.env
  systemctl restart celestial-panel.service
  expect "survey.sh runs to its end where most of what it reads is missing" 'grep -q "^=== Heat again" <<< "$output" && grep -q "^=== celestial" <<< "$output" && grep -E -q "^=== [0-9]+ BAD" <<< "$output"'
  expect "its verdicts are good where the container is as the Pi should be, and BAD where it is not" \
    'grep -q "^good  celestial-app runs: active" <<< "$output" && grep -q "^good  /data is there and used" <<< "$output" && grep -q "^good  no log on the card" <<< "$output" && grep -q "^BAD   core 3 is kept free for the panel" <<< "$output" && grep -q "^BAD   GPIO 18" <<< "$output"'

  output="$(timeout 120 bash /device/acceptance/survey.sh 2>&1)"
  expect "and says so when there are none" 'grep -q "^note  chosen in stage 2, the panel.s flags: none, so the defaults$" <<< "$output"'

  output="$(bash /device/acceptance/wifi.sh stop 2>&1)"
  expect "wifi.sh stop without a start says so" 'grep -q "run wifi.sh start first" <<< "$output"'
  nmcli connection add type wifi con-name "Our Net" ssid "Home & Hearth" > /dev/null
  bash /device/acceptance/wifi.sh start > /dev/null 2>&1
  expect "wifi.sh starts at once, and again after a restart" \
    '[[ "$(systemctl is-active acceptance-wifi.service)" == active && "$(systemctl is-enabled acceptance-wifi.service)" == enabled ]]'
  wait_until 10 "it writes to the card what NetworkManager said, in a file of root's alone" \
    'grep -q "NetworkManager" /var/lib/celestial-acceptance-wifi/wifi.txt && [[ "$(stat -c "%a %U" /var/lib/celestial-acceptance-wifi)" == "700 root" ]]'

  output="$(bash /device/acceptance/boots.sh show 2>&1)"
  expect "boots.sh show without a start says so" 'grep -q "run boots.sh start first" <<< "$output"'
  bash /device/acceptance/boots.sh start > /dev/null 2>&1
  output="$(bash /device/acceptance/boots.sh start 2>&1)"
  expect "boots.sh start twice changes nothing the second time" \
    'grep -q "already on, with 0 starts" <<< "$output" && [[ "$(systemctl is-enabled acceptance-boots.service)" == enabled ]]'

  finish acceptance
}

# Stops everything that uses /data, unmounts it, and overwrites part of the image, as a failing card would
damage_image() {
  systemctl stop celestial-select.service
  systemctl stop data.mount
  wait_until 20 "the image is released once /data is unmounted" '[[ -z "$(losetup --associated /var/lib/celestial/data.img)" ]]'
  dd if="$1" of=/var/lib/celestial/data.img bs=1k count="$2" conv=notrunc status=none
  sync
}

phase_damage_repairable() {
  echo "-- damaging the data filesystem in a way e2fsck can repair (the first superblock is gone)"
  runuser -u celestial -- sh -c 'echo kept > /data/app/kept'
  # What an ordinary restart leaves, and what a crash does
  mkdir -p /var/lib/systemd/pstore/1
  echo "[   12.3] reboot: Restarting system" > /var/lib/systemd/pstore/console-ramoops-0
  expect "format-data refuses an image that is mounted" \
    '! /usr/local/lib/celestial/format-data /var/lib/celestial/data.img 2> /dev/null && [[ -e /data/app/kept ]]'
  damage_image /dev/zero 64
  expect "the filesystem can no longer be mounted as it is" '! mount -o loop,ro /var/lib/celestial/data.img /mnt 2> /dev/null'
  finish damage-repairable
}

# The recorder was switched on in the acceptance phase, so every start since has to have left its line
check_recorder() {
  wait_until 30 "the recorder has written this start down" '[[ "$(wc -l < /var/lib/celestial-acceptance/boots.txt)" == '"$1"' ]]'
  tail -n 1 /var/lib/celestial-acceptance/boots.txt | sed 's/^/        /'
}

phase_after_repair() {
  echo "-- after a boot with the repairable damage"
  wait_until 30 "the panel, the app and the updater run" all_running
  expect "the check repaired the filesystem and said so" \
    '[[ "$(systemctl is-active celestial-data-check.service)" == active ]] && journalctl -u celestial-data-check.service --no-pager | grep -q "FILE SYSTEM WAS MODIFIED"'
  expect "/data is mounted with what was stored in it" 'mountpoint -q /data && [[ "$(cat /data/app/kept)" == kept ]]'
  expect "the app is on /data/app" '[[ "$(command_line app)" == *"--data=/data/app"* ]]'
  check_recorder 1
  expect "it has the kernel's last messages of an ordinary restart down as no crash, and why an install was refused" \
    'tail -n 1 /var/lib/celestial-acceptance/boots.txt | grep -q " last_result=refused last_reason=the_clock_is_not_set_yet;_try_again_in_a_minute .* crash_logs=0$"'
  echo "[   45.6] sysrq: Trigger a crash" > /var/lib/systemd/pstore/1/dmesg-ramoops-0
  finish after-repair
}

phase_damage_gutted() {
  echo "-- damaging the data filesystem so that e2fsck can only save an empty one (noise over the first 8 MiB)"
  damage_image /dev/urandom 8192
  finish damage-gutted
}

phase_after_gutted() {
  echo "-- after a boot with the gutted filesystem"
  wait_until 30 "the panel, the app and the updater run" all_running
  expect "the check repaired what it could; what was stored is gone" \
    '[[ "$(systemctl is-active celestial-data-check.service)" == active ]] && mountpoint -q /data && [[ ! -e /data/app/kept ]]'
  expect "the repair did not grow the image file (e2fsck was kept inside it by a loop device)" \
    '[[ "$(stat -c %s /var/lib/celestial/data.img)" == 1073741824 ]]'
  expect "the three directories were put back with their owners" \
    '[[ "$(stat -c "%U:%G %a" /data/releases /data/state /data/app | tr "\n" " ")" == "root:root 755 root:root 755 celestial:celestial 750 " ]]'
  expect "so data is usable and the app is on /data/app" \
    'grep -q "\"data_usable\": true" /run/celestial/select.json && [[ "$(command_line app)" == *"--data=/data/app"* ]]'
  check_recorder 2
  expect "and a crash as one" 'tail -n 1 /var/lib/celestial-acceptance/boots.txt | grep -q " crash_logs=1$"'
  finish after-gutted
}

phase_damage_beyond_repair() {
  echo "-- damaging the data filesystem beyond repair (noise over the whole image)"
  damage_image /dev/urandom 1048576
  finish damage-beyond-repair
}

phase_unusable() {
  local output

  echo "-- after a boot with a data filesystem that cannot be repaired"
  wait_until 30 "the boot does not wait for /data: the panel, the app and the updater run" all_running
  expect "the check failed and said why" \
    '[[ "$(systemctl is-failed celestial-data-check.service)" == failed ]] && journalctl -u celestial-data-check.service --no-pager | grep -q "could not repair"'
  expect "the loop device used for the check was given back" '[[ -z "$(losetup --associated /var/lib/celestial/data.img)" ]]'
  expect "the mount was not attempted" \
    '! mountpoint -q /data && [[ "$(systemctl show --property=ActiveState --value data.mount)" == inactive && "$(systemctl show --property=Result --value data.mount)" == success ]] && [[ -z "$(losetup --associated /var/lib/celestial/data.img)" ]]'
  expect "the selector ran after that and found data unusable" 'grep -q "\"data_usable\": false" /run/celestial/select.json'
  expect "the app got the directory in /run" '[[ "$(command_line app)" == *"--data=/run/celestial/volatile"* ]]'
  expect "nothing can be written under the mount point" '! touch /data/probe 2> /dev/null'

  check_recorder 3
  output="$(bash /device/acceptance/boots.sh stop 2>&1)"
  expect "boots.sh names the start with the unusable card, and what was wrong with it" \
    'grep -E -q "^BAD   start=3: .*the settings and releases on the card were not usable; .*a unit failed" <<< "$output"'
  expect "it has the seconds to the first picture of all three" 'grep -E -q "^note  seconds from the kernel.s start to the first picture:( [0-9]+){3}$" <<< "$output"'
  expect "boots.sh stop leaves nothing behind" \
    '[[ ! -e /var/lib/celestial-acceptance && ! -e /etc/systemd/system/acceptance-boots.service && -z "$(find /etc/systemd -name "acceptance-boots*")" ]]'

  output="$(bash /device/acceptance/wifi.sh stop 2>&1)"
  expect "wifi.sh stop has what was written before this start of the Pi, and since" \
    '(($(grep -c "^=== the recorder starts" <<< "$output") == 4)) && grep -q "autoconnect:state:device" <<< "$output" && grep -q "NetworkManager" <<< "$output"'
  expect "without the name of any network" 'grep -q "(a network)" <<< "$output" && ! grep -Eq "Our Net|Home & Hearth|Home: Net" <<< "$output"'
  expect "and leaves nothing behind" \
    '[[ ! -e /var/lib/celestial-acceptance-wifi && -z "$(find /etc/systemd /run -name "*acceptance-wifi*" 2> /dev/null)" ]]'

  echo "-- erasing the storage, as the recovery page does, when even the image file is gone"
  rm /var/lib/celestial/data.img
  systemctl start --no-block celestial-erase-data.service
  finish unusable
}

phase_after_erase() {
  echo "-- after the erase and the restart"
  wait_until 30 "the panel, the app and the updater run" all_running
  expect "the check unit made the new filesystem" \
    '[[ "$(systemctl is-active celestial-data-check.service)" == active ]] && journalctl -u celestial-data-check.service --no-pager | grep -q "holds a new, empty filesystem"'
  expect "/data is mounted and empty" 'mountpoint -q /data && [[ -z "$(find /data/app /data/releases /data/state -mindepth 1)" ]]'
  expect "the request to erase is gone, so the next boot keeps what is stored" '[[ ! -e /var/lib/celestial/erase-requested ]]'
  expect "releases and state are root's 0755, app is celestial's 0750" \
    '[[ "$(stat -c "%U:%G %a" /data/releases /data/state /data/app | tr "\n" " ")" == "root:root 755 root:root 755 celestial:celestial 750 " ]]'
  expect "256 MiB is reserved for root; the image is still 1 GiB and fully allocated" \
    '[[ "$(dumpe2fs -h /var/lib/celestial/data.img 2> /dev/null | sed -n "s/^Reserved block count: *//p")" == 65536 && "$(stat -c %s /var/lib/celestial/data.img)" == 1073741824 ]] && (($(du -k /var/lib/celestial/data.img | cut -f 1) >= 1048576))'
  expect "the selector finds data usable and the app is on /data/app" \
    'grep -q "\"data_usable\": true" /run/celestial/select.json && [[ "$(command_line app)" == *"--data=/data/app"* ]]'
  finish after-erase
}

case "${1:-}" in
  provision) phase_provision ;;
  units) phase_units ;;
  acceptance) phase_acceptance ;;
  damage-repairable) phase_damage_repairable ;;
  after-repair) phase_after_repair ;;
  damage-gutted) phase_damage_gutted ;;
  after-gutted) phase_after_gutted ;;
  damage-beyond-repair) phase_damage_beyond_repair ;;
  unusable) phase_unusable ;;
  after-erase) phase_after_erase ;;
  *)
    echo "usage: integration.sh <phase>; run.sh has the phases in their order" >&2
    exit 2
    ;;
esac
