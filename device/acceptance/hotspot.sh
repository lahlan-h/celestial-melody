#!/usr/bin/env bash
# Finds out why phones cannot join the setup hotspot. SSH does not reach the Pi while it runs a hotspot, so this runs
# by itself: it writes down what the Pi sees while phones try, first with the app's own hotspot and then with up to
# four of its own, and puts the Pi back on its Wi-Fi at the end. The Wi-Fi's profile is copied first and put back at the
# end, half an hour after the start at the latest and three minutes after every start of the Pi, until "clean": a
# display that was reset meanwhile is not lost. Until "clean" it also undoes every later reset, so that comes before
# the display is set up for good or given away.
#   sudo ./hotspot.sh start   returns at once and says what to do with the phone
#   sudo ./hotspot.sh print   afterwards: what was written down, without the names of networks
#   sudo ./hotspot.sh clean   takes everything off the Pi again, the copy of the profile too
set -uo pipefail

DIRECTORY=/var/lib/celestial-acceptance-hotspot
PROFILES="$DIRECTORY/profiles"
RECORD="$DIRECTORY/record.txt"
CURSOR="$DIRECTORY/journal.cursor"
KERNEL_CURSOR="$DIRECTORY/kernel.cursor"
# The installer replaces the folder this file comes in, so what runs later is a copy that stays
SELF="$DIRECTORY/hotspot.sh"
SAVED_PROFILES=/etc/NetworkManager/system-connections
SHOWN_PASSWORD=/data/app/hotspot-password
NAMES="$DIRECTORY/names"
# There from the moment the radio's driver is loaded anew until the Pi restarts, which is what puts the driver back
RELOADED=/run/celestial-acceptance-hotspot.reloaded
LIFELINE=acceptance-hotspot-lifeline
WORKER=acceptance-hotspot
BACKSTOP=acceptance-hotspot-backstop
INTERFACE=wlan0
APP=celestial-app.service
APP_HOTSPOT=Hotspot

# How long the worker waits for the display to be reset from a phone, and how long phones then get with the app's own
# hotspot and with each of the others. The worker is ended after WORKER_MINUTES whatever it is doing, and the
# backstop comes after that.
RESET_PATIENCE_SECONDS=300
OWN_SECONDS=180
TRY_SECONDS=120
# Less than the worker is given to end in and than the lifeline is given in all, with one more join on top
RESTORE_SECONDS=200
WORKER_MINUTES=24
BACKSTOP_MINUTES=30
# Typed on a phone up to three times, so it is short; it guards a network that exists for two minutes
TRY_PASSWORD=hellohello
TRIES=(try-1 try-2 try-3-open try-4)
# The driver's features 13, 19 and 20, as its source numbers them: the radio's own firmware doing the handshake when
# the Pi joins a network, the same for WPA3, and when the Pi is the hotspot. Without them wpa_supplicant does it.
# Nobody has checked the numbers against this kernel: "the driver's features" in the record shows what they did.
WITHOUT_FIRMWARE_HANDSHAKE=0x182000

usage() {
  sed -n '2,10s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

stamp() {
  echo "$(date +%Y-%m-%dT%H:%M:%S), up $(cut -d ' ' -f 1 /proc/uptime) s"
}

# Runs a command for at most that many seconds: a radio whose firmware has crashed can keep its tools waiting for
# ever. What the kernel itself holds on to cannot be ended like this, and that is what the backstop's restart is for.
limited() {
  timeout --kill-after=5 "$@"
}

nm() {
  limited 75 nmcli "$@"
}

# Puts the mode of what the radio is connected with into MODE, and its profile into ACTIVE: "ap" for a hotspot,
# anything else for a network it has joined. Fails while it is connected with nothing, or only trying to.
read_radio() {
  local state=""
  ACTIVE="" MODE=""
  { read -r state; read -r ACTIVE; } < <(nm --get-values GENERAL.STATE,GENERAL.CON-UUID device show "$INTERFACE" 2> /dev/null)
  [[ "$state" == 100* && -n "$ACTIVE" ]] || return 1
  MODE="$(nm --get-values 802-11-wireless.mode connection show uuid "$ACTIVE" 2> /dev/null)"
}

is_hotspot_on() {
  read_radio && [[ "$MODE" == ap ]]
}

# Whether the Pi is on a Wi-Fi network: the one it was on, or one it was given by a phone since.
is_home() {
  read_radio && [[ "$MODE" != ap ]]
}

# Whether a copy of a profile is whole: one cut short by a pulled plug must never be put in the original's place.
is_whole() {
  [[ -s "$1" ]] && grep -q '^uuid=' "$1" && grep -q '^ssid=' "$1"
}

start() {
  local file own uuid copied=0 fresh="$PROFILES.new"
  if systemctl is-active --quiet "$WORKER.service"; then
    echo "hotspot.sh: it is already running" >&2
    return 1
  fi
  if [[ "$(systemctl is-active "$LIFELINE.service")" == activating ]]; then
    echo "hotspot.sh: the lifeline of the last test is at work; try again in a minute" >&2
    return 1
  fi
  if ! is_home; then
    echo "hotspot.sh: the Pi is not on a Wi-Fi, so there is nothing to come back to" >&2
    return 1
  fi
  own="$(grep -l "^uuid=$ACTIVE\$" "$SAVED_PROFILES"/*.nmconnection 2> /dev/null | head -n 1)"
  if [[ -z "$own" ]] || ! is_whole "$own"; then
    echo "hotspot.sh: the profile of the Wi-Fi the Pi is on is not in $SAVED_PROFILES, so it cannot be copied" >&2
    return 1
  fi

  # The copies hold the Wi-Fi's password, as the originals do, so they get the originals' protection. The copies of
  # the last time stay until the new ones are whole.
  install -d -m 0700 "$DIRECTORY"
  rm -rf "$fresh"
  install -d -m 0700 "$fresh"
  for file in "$SAVED_PROFILES"/*.nmconnection; do
    # A hotspot's profile is no way back
    if is_whole "$file" && ! grep -q '^mode=ap$' "$file"; then
      install -m 0600 "$file" "$fresh/" && cmp --silent "$file" "$fresh/$(basename "$file")" && copied=$((copied + 1))
    fi
  done
  if ((copied == 0)) || ! cmp --silent "$own" "$fresh/$(basename "$own")"; then
    echo "hotspot.sh: the Wi-Fi's profile could not be copied" >&2
    return 1
  fi
  rm -rf "$PROFILES"
  mv "$fresh" "$PROFILES"
  # The networks' names as they are said, for print: the profile spells one with other than plain letters in numbers
  for file in "$PROFILES"/*.nmconnection; do
    uuid="$(sed -n 's/^uuid=//p' "$file" | head -n 1)"
    # Said in a language the Pi is sure to have: in one it lacks, nmcli puts "?" for every other letter
    LC_ALL=C.UTF-8 nm --get-values 802-11-wireless.ssid,connection.id --escape no connection show uuid "$uuid" 2> /dev/null
  done > "$NAMES"
  chmod 0600 "$NAMES"
  [[ "${BASH_SOURCE[0]}" -ef "$SELF" ]] || install -m 0700 "${BASH_SOURCE[0]}" "$SELF"
  rm -f "$RECORD" "$CURSOR" "$KERNEL_CURSOR"

  cat > "/etc/systemd/system/$LIFELINE.service" << END
[Unit]
Description=celestial-melody acceptance run: puts the Pi back on its Wi-Fi

[Service]
Type=oneshot
ExecStart=/bin/bash "$SELF" rescue
TimeoutStartSec=8min
END
  cat > "/etc/systemd/system/$LIFELINE.timer" << END
[Unit]
Description=celestial-melody acceptance run: puts the Pi back on its Wi-Fi after a restart

[Timer]
OnBootSec=3min
OnUnitActiveSec=10min
AccuracySec=1s

[Install]
WantedBy=timers.target
END
  systemctl daemon-reload
  # For the next start of the Pi only. Running now, from an earlier test, it would end this one within ten minutes; and
  # started now it would run at once, three minutes after boot being long past. Until then there is the backstop.
  systemctl stop "$LIFELINE.timer" 2> /dev/null
  systemctl enable --quiet "$LIFELINE.timer" || { echo "hotspot.sh: the lifeline could not be set up" >&2; return 1; }
  systemctl stop "$BACKSTOP.timer" "$BACKSTOP.service" 2> /dev/null
  systemctl reset-failed "$BACKSTOP.service" "$WORKER.service" 2> /dev/null
  # A rescue that fails is followed by a restart of the Pi, which gives the radio and NetworkManager a new start. Only
  # this timer does that: it is gone after the restart, so there is one restart and no more.
  systemd-run --quiet --unit="$BACKSTOP" --on-active="${BACKSTOP_MINUTES}min" --on-unit-active=10min \
    --timer-property=AccuracySec=1s /bin/sh -c "systemctl start $LIFELINE.service || systemctl reboot" ||
    { echo "hotspot.sh: the backstop could not be set up" >&2; return 1; }
  # Everything that brings the Pi back is on the card before anything takes it off its Wi-Fi
  sync
  systemd-run --quiet --unit="$WORKER" --collect \
    --property=RuntimeMaxSec="${WORKER_MINUTES}min" --property=TimeoutStopSec=5min /bin/bash "$SELF" work ||
    { echo "hotspot.sh: the test did not start" >&2; return 1; }

  cat << END
The test is running. The Pi comes back to its Wi-Fi by itself: when the test is over, in about twenty minutes, or after
the backstop, $BACKSTOP_MINUTES minutes from now. If it is not back after 40 minutes, unplug it, plug it in and wait ten minutes.
DO NOT write the card again.

Before you begin: in the phone's Wi-Fi settings, forget celestial-melody-setup if it is listed. The reset below also
forgets the PIN, Spotify and the two dates, as before.

1. Now, on the phone, in the dashboard: Settings, "About this display", "Reset this display". You have $((RESET_PATIENCE_SECONDS / 60)) minutes.
   If you miss them, do not reset later: wait for the Pi to come back and run this again.
2. For the next $((OWN_SECONDS / 60)) minutes try to join with the code on the panel, two or three times. If the phone does get in, do
   not fill in the setup page.
3. Then the panel stops changing. Stay in the phone's Wi-Fi list: networks named try-... come one after the
   other, one at a time, each for $((TRY_SECONDS / 60)) minutes. Try each once and note what the phone says.
     try-1         password $TRY_PASSWORD     joined / incorrect password / unable to join / not seen
     try-2         password $TRY_PASSWORD     joined / incorrect password / unable to join / not seen
     try-3-open    no password              joined / unable to join / not seen
     try-4         password $TRY_PASSWORD     comes only if neither try-1 nor try-2 let the phone in, about a minute
                                            after try-3-open; after it the Pi restarts by itself
   A network that does not show within its $((TRY_SECONDS / 60)) minutes is "not seen": wait for the next one.
4. When the last one is gone, wait five minutes. Then, on the laptop: open_pi, and (it asks for the password)
   on_pi sudo \$A/hotspot.sh print | tee \$OUT/1-hotspot.txt
5. Leave it at that until the hotspot is mended: the test goes on bringing the Pi back to this Wi-Fi every ten
   minutes, which is what saves a reset made too late. Before the display is set up for good or given away:
   on_pi sudo \$A/hotspot.sh clean
END
}

# Adds to the record what NetworkManager, its helper, the app and the radio's driver have said since the last
# time. The journal is in memory and small, and a pulled plug takes it, so this is done every few seconds.
write_journal() {
  limited 30 journalctl --boot --unit=NetworkManager.service --unit=wpa_supplicant.service --unit="$APP" \
    --cursor-file="$CURSOR" --no-pager --quiet --output=short-precise 2>&1
  limited 30 journalctl --boot --dmesg --cursor-file="$KERNEL_CURSOR" --no-pager --quiet --output=short-precise 2>&1 |
    grep -E -i 'brcmf|ieee80211|cfg80211|mmc1' | sed 's/^/kernel: /'
  sync "$RECORD"
}

# A phone that got in has asked for an address and been answered; one that never answered has the flags 0x0. The
# addresses are those that NetworkManager gives out on a hotspot, so the router of a moment ago is no phone.
has_phone() {
  awk -v interface="$INTERFACE" 'NF == 6 && $6 == interface && $3 != "0x0" && $1 ~ /^10\.42\./ { found = 1 }
    END { exit !found }' /proc/net/arp
}

who_is_on() {
  local stations
  echo "--- $(stamp); stations the radio knows, and whom the Pi gave an address"
  if stations="$(limited 10 iw dev "$INTERFACE" station dump 2>&1)"; then
    grep -E '^Station|authorized|associated|signal:' <<< "$stations" || echo "(no station)"
  else
    echo "the radio did not answer: $stations"
  fi
  grep -v '^IP address' /proc/net/arp || true
}

# Whether the password that the app shows on the panel is the one its hotspot has. Neither is written down.
compare_passwords() {
  local saved shown
  saved="$(nm --show-secrets --get-values 802-11-wireless-security.psk connection show uuid "$1" 2> /dev/null)"
  shown="$(cat "$SHOWN_PASSWORD" 2> /dev/null)"
  if [[ -z "$saved" || -z "$shown" ]]; then
    echo "the hotspot's password and the one the app shows could not be compared (${#saved} characters in the profile, ${#shown} shown)"
  elif [[ "$saved" == "$shown" ]]; then
    echo "the hotspot's password is the one the app shows: yes (${#saved} characters)"
  else
    echo "the hotspot's password is the one the app shows: NO (${#saved} characters in the profile, ${#shown} shown)"
  fi
}

# Lets phones try for that many seconds and writes down who got how far. Says whether one got in.
watch_phones() {
  local seconds="$1" name="$2" end joined=1
  read_radio
  echo "=== $name is up: $(stamp)"
  echo "profiles of this name, as name:uuid:type:last used:"
  nm --get-values NAME,UUID,TYPE,TIMESTAMP connection show 2>&1 | grep "^$name:"
  nm connection show uuid "$ACTIVE" 2>&1 | grep -E '^(connection\.(id|uuid|type|permissions)|802-11-wireless|ipv[46]\.method)' || true
  [[ "$name" == "$APP_HOTSPOT" ]] && compare_passwords "$ACTIVE"
  limited 10 iw dev "$INTERFACE" info 2>&1
  end=$((SECONDS + seconds))
  while ((SECONDS < end)); do
    sleep 20
    who_is_on
    write_journal
    has_phone && joined=0
  done
  if ((joined == 0)); then
    echo "=== $name ends, and a phone got in: $(stamp)"
  else
    echo "=== $name ends, and no phone got in: $(stamp)"
  fi
  return "$joined"
}

# Has NetworkManager and its helper say every step of a phone's attempt, or only what they say ordinarily. Keys are
# not printed at either level, as far as is known: that would take a wpa_supplicant started with -K. print_record
# takes out the passwords it knows all the same.
set_detail() {
  local domains=DEFAULT supplicant=info
  if [[ "$1" == on ]]; then
    domains=DEFAULT,WIFI:DEBUG,SUPPLICANT:DEBUG,DHCP4:DEBUG,SHARING:DEBUG
    supplicant=debug
  fi
  nm general logging level INFO domains "$domains" 2>&1
  limited 10 busctl set-property fi.w1.wpa_supplicant1 /fi/w1/wpa_supplicant1 fi.w1.wpa_supplicant1 DebugLevel s "$supplicant" 2>&1
}

# A hotspot that is kept in memory only: on the card the app would take it for a network to come back to. try-1,
# which nmcli saves by itself, is deleted at every turn instead. The arguments are what differs from an open network.
add_hotspot() {
  local name="$1"
  shift
  nm connection add save no type wifi ifname "$INTERFACE" con-name "$name" autoconnect no ssid "$name" \
    802-11-wireless.mode ap ipv4.method shared ipv6.method ignore "$@" &&
    nm --wait 30 connection up "$name"
}

# What "nmcli device wifi hotspot" asks for on this radio, said outright, without protected management frames.
with_password_only() {
  add_hotspot "$1" wifi-sec.key-mgmt wpa-psk wifi-sec.proto rsn wifi-sec.pairwise ccmp wifi-sec.group ccmp \
    wifi-sec.pmf disable wifi-sec.psk "$TRY_PASSWORD"
}

# What the radio's driver can do as it is loaded now, which is where a feature that was switched off is missing.
write_features() {
  echo "the driver's options: $(limited 10 modprobe --showconfig 2> /dev/null | grep brcmfmac | tr '\n' ';')"
  echo "the driver's features:"
  cat /sys/kernel/debug/ieee80211/phy*/features /sys/kernel/debug/brcmfmac/*/features 2>&1 | head -n 40
  limited 10 iw list 2>&1
}

# Loads the radio's driver again with the firmware's own handshake switched off. The only radio is gone for a
# moment, and what it is like afterwards nobody knows, so the test ends with a restart of the Pi once this has run.
reload_radio() {
  local waited=0 module state=0
  : > "$RELOADED"
  for module in brcmfmac_wcc brcmfmac_cyw brcmfmac_bca; do
    limited 30 modprobe --remove "$module" 2> /dev/null
  done
  limited 30 modprobe --remove brcmfmac 2>&1 || return 1
  limited 30 modprobe brcmfmac feature_disable="$WITHOUT_FIRMWARE_HANDSHAKE" 2>&1 || return 1
  while ((waited < 40)); do
    sleep 4
    waited=$((waited + 4))
    # From 30, "disconnected", the radio is there and NetworkManager has it
    state="$(nm --get-values GENERAL.STATE device show "$INTERFACE" 2> /dev/null)"
    [[ "${state%% *}" =~ ^[0-9]+$ ]] && ((${state%% *} >= 30)) && break
  done
  echo "waited $waited s for the radio"
  write_features
  write_journal
  ((waited < 40))
}

# Starts one of the test's own hotspots.
start_try() {
  case "$1" in
    try-1)
      # What the app did up to 0.4.0 as first installed: nmcli chooses the settings and saves the profile
      nm --wait 30 device wifi hotspot ifname "$INTERFACE" con-name "$1" ssid "$1" password "$TRY_PASSWORD"
      ;;
    try-2)
      # What the app does since. Without protected management frames NetworkManager offers WPA2 alone, not WPA3 too
      with_password_only "$1"
      ;;
    try-3-open)
      # No password at all: if not even this lets a phone in, the fault is not in the handshake
      add_hotspot "$1"
      ;;
    try-4)
      reload_radio && with_password_only "$1"
      ;;
  esac
}

delete_tries() {
  local name
  for name in "${TRIES[@]}"; do
    nm connection down "$name" > /dev/null 2>&1
    nm connection delete "$name" > /dev/null 2>&1
  done
}

write_facts() {
  dpkg-query --show network-manager wpasupplicant firmware-brcm80211 dnsmasq-base iw 2>&1
  uname -r
  limited 10 dmesg | grep -i -E 'brcmfmac.*(firmware|version|clm)' | tail -n 8
  limited 10 iw reg get 2>&1 | head -n 4
  write_features
  echo "profiles, as name:uuid:type:last used:"
  nm --get-values NAME,UUID,TYPE,TIMESTAMP connection show 2>&1
}

work() {
  local waited=0 name password_worked=no
  exec >> "$RECORD" 2>&1
  trap 'finish' EXIT
  trap 'exit 143' TERM INT

  echo "=== the test starts: $(stamp)"
  write_facts
  # What was said before the test is not the test's
  limited 30 journalctl --boot --cursor-file="$CURSOR" --no-pager --quiet --lines=1 > /dev/null 2>&1
  limited 30 journalctl --boot --dmesg --cursor-file="$KERNEL_CURSOR" --no-pager --quiet --lines=1 > /dev/null 2>&1
  set_detail on

  echo "=== waiting for the display to be reset: $(stamp)"
  while ! is_hotspot_on && ((waited < RESET_PATIENCE_SECONDS)); do
    sleep 5
    waited=$((waited + 5))
    ((waited % 30 == 0)) && write_journal
  done
  write_journal
  if is_hotspot_on; then
    watch_phones "$OWN_SECONDS" "$APP_HOTSPOT"
  else
    echo "=== the display was not reset, so the app's own hotspot was not seen: $(stamp)"
  fi

  # From here the app would start its own hotspot again under the others
  limited 30 systemctl stop "$APP"
  nm connection down "$APP_HOTSPOT" > /dev/null 2>&1
  for name in "${TRIES[@]}"; do
    # Loading the driver again is for when a password did not work in any other way
    [[ "$name" == try-4 && "$password_worked" == yes ]] && continue
    delete_tries
    limited 10 ip neighbour flush dev "$INTERFACE" 2> /dev/null
    if start_try "$name"; then
      watch_phones "$TRY_SECONDS" "$name" && [[ "$name" != try-3-open ]] && password_worked=yes
    else
      echo "=== $name did not start: $(stamp)"
      write_journal
    fi
  done
}

finish() {
  trap - EXIT
  # A second request to stop must not end this half way
  trap '' TERM INT
  restart_if_reloaded
  set_detail off
  echo "=== back to the Wi-Fi: $(stamp)"
  restore
  write_journal
  echo "=== the test is over: $(stamp)"
  sync
}

# After the driver was loaded anew, nothing is asked of the radio or of NetworkManager any more: the profiles go
# back as files and the Pi restarts, which undoes everything else that the test did.
restart_if_reloaded() {
  [[ -e "$RELOADED" ]] || return 0
  echo "=== restarting the Pi, which loads the radio's driver as it was: $(stamp)"
  put_back_profiles
  systemctl reboot
  exit 0
}

# Puts back, as files, the copied profiles that are gone from the card. One that is still there is left alone, and
# so is every other file: a copy is named after its profile's own number, which no other has.
put_back_profiles() {
  local file uuid target
  for file in "$PROFILES"/*.nmconnection; do
    is_whole "$file" || continue
    uuid="$(sed -n 's/^uuid=//p' "$file" | head -n 1)"
    grep -q -s "^uuid=$uuid\$" "$SAVED_PROFILES"/*.nmconnection && continue
    target="$SAVED_PROFILES/$uuid.nmconnection"
    install -m 0600 "$file" "$target.new" && mv "$target.new" "$target" && echo "put back $target"
  done
  sync
}

# Every saved Wi-Fi network that is not a hotspot.
saved_networks() {
  local uuid type
  while IFS=: read -r uuid type; do
    [[ "$type" == 802-11-wireless ]] || continue
    [[ "$(nm --get-values 802-11-wireless.mode connection show uuid "$uuid" 2> /dev/null)" == ap ]] || echo "$uuid"
  done < <(nm --get-values UUID,TYPE connection show 2> /dev/null)
}

# Joins the Wi-Fi again, with the profiles put back if they are gone. The app is stopped meanwhile: it starts its
# hotspot again whenever that is gone, and the radio cannot be on both.
restore() {
  local uuid until=$((SECONDS + RESTORE_SECONDS))
  # First, and without asking NetworkManager anything: whatever else goes wrong, a restart then finds the Wi-Fi.
  # Then every time, not only after a file went back: NetworkManager does not notice a file by itself, and the one
  # time it was told may have failed.
  put_back_profiles
  nm connection reload > /dev/null 2>&1
  delete_tries
  if is_home; then
    echo "the Pi is on its Wi-Fi: $(stamp)"
    limited 30 systemctl start "$APP"
    return 0
  fi
  limited 30 systemctl stop "$APP"
  nm connection down "$APP_HOTSPOT" > /dev/null 2>&1
  while ((SECONDS < until)); do
    # NetworkManager does not scan while it runs a hotspot, and only joins a network it has seen
    nm device wifi rescan ifname "$INTERFACE" > /dev/null 2>&1
    sleep 8
    while IFS= read -r uuid; do
      ((SECONDS < until)) || break
      if nm --wait 45 connection up uuid "$uuid" > /dev/null 2>&1 && is_home; then
        echo "the Pi is back on its Wi-Fi: $(stamp)"
        limited 30 systemctl start "$APP"
        return 0
      fi
    done < <(saved_networks)
    sleep 15
  done
  echo "the Pi did not get back on its Wi-Fi; the lifeline tries again: $(stamp)"
  limited 30 systemctl start "$APP"
  return 1
}

# What the lifeline and the backstop run. A worker that is still at it would take the Pi off its Wi-Fi again, and it
# is not asked to stop, because stopping makes it restore as well.
rescue() {
  limited 30 systemctl kill --signal=KILL "$WORKER.service" 2> /dev/null
  exec >> "$RECORD" 2>&1
  restart_if_reloaded
  set_detail off > /dev/null
  # Every ten minutes until "clean", so it says something only when there is something to do
  if is_home; then
    restore > /dev/null
  else
    echo "=== the lifeline: $(stamp)"
    restore
  fi
}

# Prints a line for a plain sed, without -E, that replaces the text given, whatever is in it, with the second argument.
replacement() {
  printf 's/%s/%s/g\n' "$(printf '%s' "$1" | sed 's/[][\\.*^$/]/\\&/g')" "$2"
}

# What to take out of the record: the names and the passwords of the networks whose profiles were copied, the names
# also as the bytes that wpa_supplicant writes.
own_secrets() {
  local file name
  for file in "$PROFILES"/*.nmconnection; do
    [[ -e "$file" ]] || continue
    while IFS= read -r name; do
      ((${#name} > 2)) || continue
      replacement "$name" "(the home network)"
      replacement "$(printf '%s' "$name" | od -A n -t x1 | tr -s ' \n' ' ' | sed 's/^ //; s/ $//')" "(the home network)"
    done < <(sed -n 's/^ssid=//p; s/^id=//p' "$file"; cat "$NAMES" 2> /dev/null)
    # The app's file ends without a line end, which read reports as a failure although it has read the line
    while IFS= read -r name || [[ -n "$name" ]]; do
      ((${#name} > 2)) && replacement "$name" "(a password)"
    done < <(sed -n 's/^psk=//p' "$file"; cat "$SHOWN_PASSWORD" 2> /dev/null)
  done | awk '{ print length, $0 }' | sort -rn | cut -d ' ' -f 2-
}

print_record() {
  if [[ ! -e "$RECORD" ]]; then
    echo "nothing has been written down: run hotspot.sh start first" >&2
    return 1
  fi
  if systemctl is-active --quiet "$WORKER.service"; then
    echo "=== THE TEST IS STILL RUNNING; this is what it has so far"
  fi
  # First what the scans found, which is the neighbours' and no part of this, but not what the hotspot itself
  # announces to phones; then names in the forms that NetworkManager and wpa_supplicant write them, except the
  # test's own; of an address the last two bytes stay, which tell one phone from another through the lines of one
  # attempt.
  sed -f <(own_secrets) "$RECORD" |
    sed -E "/(RSN|WPA) IE|RSNE|[Bb]eacon (head|tail)/!{/wifi-ap:|wifi-scan|BSS: |Scan SSID|scan results|[Hh]exdump|roamed from BSSID|: +([0-9a-f]{2} ){6,}/d}
      s/([\"'])(celestial-melody-setup|try-[1-4](-open)?)\1/<<\2>>/g
      s/('ssid' value )'.*'\$/\1'(a network)'/
      s/(ssid)('? value |[ =:]+)'.*'/\1\2'(a network)'/Ig
      s/(ssid)([ =:]+)\"[^\"]*\"/\1\2\"(a network)\"/Ig
      s/(wireless network|Wi-Fi network|access point|could not join) (\"[^\"]*\"|'[^']*')/\1 \"(a network)\"/Ig
      s/(DHCP[A-Z]+\([^)]*\)( [0-9.]+)? ([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2}) .*/\1/
      s/(client provides name: ).*/\1(a name)/
      s/([0-9A-Fa-f]{2}:){4}([0-9A-Fa-f]{2}:[0-9A-Fa-f]{2})/..:\2/g
      s#(/(Stations|Peers)/)[0-9A-Fa-f]{8}([0-9A-Fa-f]{4})#\1..\3#g
      s/<<([^<>]*)>>/'\1'/g"
  echo "hotspot.sh: before the display is set up for good or given away: sudo hotspot.sh clean" >&2
}

clean() {
  if systemctl is-active --quiet "$WORKER.service"; then
    echo "hotspot.sh: the test is still running" >&2
    return 1
  fi
  if ! is_home; then
    echo "hotspot.sh: the Pi is not on a Wi-Fi, so the copy of the profile and the lifeline stay" >&2
    return 1
  fi
  delete_tries
  systemctl stop "$BACKSTOP.timer" 2> /dev/null
  systemctl disable --quiet --now "$LIFELINE.timer" 2> /dev/null
  rm -f "/etc/systemd/system/$LIFELINE.service" "/etc/systemd/system/$LIFELINE.timer"
  systemctl daemon-reload
  systemctl reset-failed "$LIFELINE.service" "$BACKSTOP.service" 2> /dev/null
  rm -rf "$DIRECTORY"
  sync
  echo "=== the test, its record and the copy of the Wi-Fi's profile are gone from the Pi."
  echo "    Nothing brings the Pi back by itself any more: do not reset the display until the hotspot is mended."
}

[[ $# -eq 1 ]] || usage
[[ "$(id -u)" == 0 ]] || { echo "hotspot.sh: run this with sudo" >&2; exit 1; }
case "$1" in
  start) start ;;
  work) work ;;
  rescue) rescue ;;
  print) print_record ;;
  clean) clean ;;
  *) usage ;;
esac
