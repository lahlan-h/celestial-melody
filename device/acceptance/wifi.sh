#!/usr/bin/env bash
# Writes down what the Wi-Fi does while SSH cannot reach the Pi, on the card, because the journal is in memory and
# goes with the power. Without this, a display that does not come back to its Wi-Fi leaves nothing to look at.
#   sudo ./wifi.sh start   from now on, also after a restart, every two minutes
#   sudo ./wifi.sh stop    prints it all, without the names of networks, and takes the recorder off the Pi again
set -uo pipefail

RECORDER=acceptance-wifi.service
RECORDER_FILE="/etc/systemd/system/$RECORDER"
DIRECTORY=/var/lib/celestial-acceptance-wifi
RECORD="$DIRECTORY/wifi.txt"
# In memory, so that each start of the Pi begins with its first line
CURSOR=/run/celestial-acceptance-wifi.cursor
SECONDS_BETWEEN=120

usage() {
  sed -n '2,5s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

start_recording() {
  local script
  script="$(realpath "${BASH_SOURCE[0]}")"
  if [[ -e "$RECORDER_FILE" ]]; then
    echo "the recorder is already on"
    return
  fi
  # Until it is printed the record holds the names of networks
  install -d -m 0700 "$DIRECTORY"
  cat > "$RECORDER_FILE" << END
[Unit]
Description=celestial-melody acceptance run: writes down what the Wi-Fi does

[Service]
Type=exec
ExecStart=/bin/bash "$script" record

[Install]
WantedBy=multi-user.target
END
  systemctl daemon-reload
  if systemctl enable --now "$RECORDER" 2> /dev/null; then
    echo "the recorder is on"
  else
    echo "wifi.sh: the recorder did not start" >&2
    return 1
  fi
}

stamp() {
  echo "$(date +%Y-%m-%dT%H:%M:%S), up $(cut -d ' ' -f 1 /proc/uptime) s"
}

# Adds what is new since the last time. What has not changed is not written again: a night without the router is
# not to be a night of writing to the card.
write_news() {
  local now lines
  now="$(nmcli --terse --fields AUTOCONNECT,STATE,DEVICE connection show 2>&1)"
  lines="$(journalctl --boot --unit=NetworkManager.service --unit=wpa_supplicant.service --unit=celestial-app.service \
    --cursor-file="$CURSOR" --no-pager --quiet --output=short-iso 2>&1)"
  if [[ "$now" != "${last_state:-}" || -n "$lines" ]]; then
    {
      echo "--- $(stamp); autoconnect:state:device of each saved network"
      echo "$now"
      [[ -z "$lines" ]] || echo "$lines"
    } >> "$RECORD"
    sync "$RECORD"
    last_state="$now"
  fi
}

record() {
  echo "=== the recorder starts: $(stamp)" >> "$RECORD"
  while true; do
    write_news
    sleep "$SECONDS_BETWEEN"
  done
}

# The names of the saved networks, and what they are saved under
network_names() {
  local id
  while IFS= read -r id; do
    echo "$id"
    nmcli --get-values 802-11-wireless.ssid --escape no connection show uuid "$id" 2> /dev/null
    nmcli --get-values connection.id --escape no connection show uuid "$id" 2> /dev/null
  done < <(nmcli --get-values UUID connection show 2> /dev/null)
}

print_record() {
  local text name
  text="$(cat "$RECORD")"
  while IFS= read -r name; do
    # Shorter ones would take ordinary words apart
    ((${#name} > 2)) && text="${text//"$name"/(a network)}"
  done < <(network_names | awk '{ print length, $0 }' | sort -rn | cut -d ' ' -f 2-)
  # Networks that are no longer saved, as NetworkManager and its helper write them
  sed -E "s/(([0-9A-Fa-f]{2}:){5}[0-9A-Fa-f]{2})/(an address)/g; s/could not join \"[^\"]*\"/could not join \"(a network)\"/g; s/(ssid|SSID)('? value |=)'[^']*'/\1\2'(a network)'/g; s/(SSID |ssid=)\"[^\"]*\"/\1\"(a network)\"/g; s/(Wi-Fi network|access point) (\"[^\"]*\"|'[^']*')/\1 \"(a network)\"/g" <<< "$text"
}

stop_recording() {
  if [[ ! -e "$RECORD" ]]; then
    echo "nothing has been recorded: run wifi.sh start first" >&2
    return 1
  fi
  systemctl disable --now "$RECORDER" 2> /dev/null
  write_news
  print_record
  rm -f "$RECORDER_FILE" "$CURSOR"
  systemctl daemon-reload
  rm -rf "$DIRECTORY"
  echo "=== the recorder is off and its file is gone from the Pi"
}

[[ $# -eq 1 ]] || usage
[[ "$(id -u)" == 0 ]] || { echo "wifi.sh: run this with sudo" >&2; exit 1; }
case "$1" in
  start) start_recording ;;
  stop) stop_recording ;;
  record) record ;;
  *) usage ;;
esac
