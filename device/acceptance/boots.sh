#!/usr/bin/env bash
# Writes down how every start of the Pi went, so that twenty cold boots, or fifty power cuts, need one SSH
# connection before and one after instead of one each.
#   sudo ./boots.sh start   from the next start on, each one leaves a line in /var/lib/celestial-acceptance/boots.txt
#   sudo ./boots.sh show    prints the lines and what is wrong with any of them
#   sudo ./boots.sh stop    prints them too, and then takes the recorder and its file off the Pi again
# The line is written about ten seconds after the picture is up, or two minutes after the recorder started if none
# comes. A start that is cut short before that leaves no line; the next one says so.
set -uo pipefail

# shellcheck source=device/acceptance/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

RECORDER=acceptance-boots.service
RECORDER_FILE="/etc/systemd/system/$RECORDER"
DIRECTORY=/var/lib/celestial-acceptance
RECORD="$DIRECTORY/boots.txt"
# Every start is counted here at once, so that one without a line is noticed
STARTS="$DIRECTORY/starts"
SECONDS_TO_LIGHT=120
# The governor could still be changed for a moment after the panel has set it
SECONDS_AFTER_LIGHT=10

usage() {
  sed -n '2,6s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

start_recording() {
  local script
  script="$(realpath "${BASH_SOURCE[0]}")"
  if [[ -e "$RECORDER_FILE" ]]; then
    echo "the recorder is already on, with $(wc -l < "$RECORD") starts written down"
    return
  fi
  mkdir -p "$DIRECTORY"
  touch "$RECORD" "$STARTS"
  # Type=exec: the boot does not wait for it, so it does not change what it measures
  cat > "$RECORDER_FILE" << EOF
[Unit]
Description=celestial-melody acceptance run: writes down how this start went

[Service]
Type=exec
ExecStart=/bin/bash "$script" record

[Install]
WantedBy=multi-user.target
EOF
  systemctl daemon-reload
  systemctl enable "$RECORDER"
  sync
  echo "the recorder is on from the next start of the Pi"
}

# Seconds since the Pi started at which something in systemd happened, or "-"
#   moment <unit> <property>
moment() {
  local microseconds
  microseconds="$(systemctl show --property="$2" --value "$1" 2> /dev/null)"
  if [[ "${microseconds:-0}" == 0 ]]; then
    echo "-"
  else
    echo "$((microseconds / 1000000)).$((microseconds / 100000 % 10))"
  fi
}

is_lit() {
  request GET /healthz 2> /dev/null || return 1
  STATUS_JSON="$RESPONSE"
  is_true lit
}

governors() {
  local file list=""
  for file in /sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_governor; do
    read_line "$file"
    list+="${list:+,}${LINE:--}"
  done
  echo "$list"
}

record_this_start() {
  local start lit_at="-" line wifi=offline slot="-" result="-" reason="-" data_usable=false
  echo "start" >> "$STARTS"
  sync "$STARTS"
  open_pause_pipe
  read_uptime
  start="$UPTIME"
  while ((UPTIME - start < SECONDS_TO_LIGHT)); do
    if is_lit; then
      lit_at="$UPTIME"
      break
    fi
    pause 0.5
    read_uptime
  done
  pause "$SECONDS_AFTER_LIGHT"

  if fetch_status 2> /dev/null; then
    is_true online && wifi=online
  fi
  if STATUS_ADDRESS=127.0.0.1:8081 request GET /v1/status 2> /dev/null; then
    STATUS_JSON="$RESPONSE"
    read_text slot; slot="${TEXT:--}"
    # The recorder's own word for "no install yet" is the dash
    read_text result; result="${TEXT:--}"
    # The fields of a line are apart by spaces
    read_text reason; [[ "$result" == refused ]] && reason="${TEXT// /_}"
  fi
  grep -Eq '"data_usable"[[:space:]]*:[[:space:]]*true' /run/celestial/select.json 2> /dev/null && data_usable=true

  line="start=$(wc -l < "$STARTS") time=$(date +%Y-%m-%dT%H:%M:%S) lit_s=$lit_at"
  line+=" check=$(systemctl is-active celestial-data-check.service)"
  line+=" check_from_s=$(moment celestial-data-check.service ExecMainStartTimestampMonotonic)"
  line+=" check_to_s=$(moment celestial-data-check.service ExecMainExitTimestampMonotonic)"
  line+=" data=$(systemctl is-active data.mount) data_mounted_s=$(moment data.mount ActiveEnterTimestampMonotonic)"
  line+=" chosen_s=$(moment celestial-select.service ExecMainStartTimestampMonotonic) data_usable=$data_usable"
  line+=" panel_s=$(moment celestial-panel.service ExecMainStartTimestampMonotonic)"
  line+=" app_s=$(moment celestial-app.service ExecMainStartTimestampMonotonic)"
  line+=" governors=$(governors) wifi=$wifi release=$slot last_result=$result last_reason=${reason:--}"
  line+=" restarts=$(systemctl show --property=NRestarts --value celestial-panel.service celestial-app.service \
    celestial-updater.service | grep . | paste -sd , -)"
  line+=" failed=$(systemctl list-units --failed --no-legend --plain | awk '{ print $1 }' | paste -sd , -)"
  line+=" card_errors=$(journalctl --dmesg --no-pager 2> /dev/null | grep -Eic 'mmc[0-9].*(error|timeout|timed out)|I/O error')"
  # The kernel keeps its last messages over an ordinary restart too, so only those of a crash count
  line+=" crash_logs=$(grep -rlaE 'sysrq: Trigger a crash|Kernel panic' /var/lib/systemd/pstore 2> /dev/null | wc -l)"
  echo "$line" >> "$RECORD"
  sync "$RECORD"
}

# Says what is wrong with one line, or nothing
faults_of() {
  local line=" $1 "
  [[ "$line" == *" lit_s=- "* ]] && echo -n "no picture in $SECONDS_TO_LIGHT s; "
  [[ "$line" == *" data_usable=true "* ]] || echo -n "the settings and releases on the card were not usable; "
  [[ "$line" =~ \ governors=performance(,performance)*\  ]] || echo -n "the processor's governor; "
  [[ "$line" == *" failed= "* ]] || echo -n "a unit failed; "
  [[ "$line" =~ \ restarts=0,0,0\  ]] || echo -n "a program had to be restarted; "
  [[ "$line" == *" card_errors=0 "* ]] || echo -n "SD card errors; "
  if [[ "$line" =~ \ data_mounted_s=([0-9]+)\.([0-9])\ chosen_s=([0-9]+)\.([0-9])\  ]] &&
    ((BASH_REMATCH[1] * 10 + BASH_REMATCH[2] > BASH_REMATCH[3] * 10 + BASH_REMATCH[4])); then
    echo -n "the release was chosen before /data was mounted; "
  fi
}

show_record() {
  local line faults lines started
  if [[ ! -e "$RECORD" ]]; then
    echo "nothing has been recorded: run boots.sh start first" >&2
    return 1
  fi
  echo "=== the starts, one a line (times ending in _s are seconds since the kernel started)"
  cat "$RECORD"
  while read -r line; do
    faults="$(faults_of "$line")"
    [[ -z "$faults" ]] || verdict BAD "${line%% *}: ${faults%; }"
  done < "$RECORD"
  lines="$(wc -l < "$RECORD")" started="$(wc -l < "$STARTS")"
  verdict_if "starts without a fault" "$((lines - ${#VERDICTS[@]})) of $lines" test "${#VERDICTS[@]}" = 0
  verdict note "$((started - lines)) starts were cut short before their line was written (or one is being written now)"
  verdict note "seconds from the kernel's start to the first picture:$(sed -E 's/.* lit_s=([^ ]*) .*/ \1/' "$RECORD" | tr -d '\n')"
  print_verdicts
}

stop_recording() {
  show_record
  systemctl disable --now "$RECORDER" 2> /dev/null
  rm -f "$RECORDER_FILE"
  systemctl daemon-reload
  rm -rf "$DIRECTORY"
  echo "the recorder is off and its file is gone from the Pi"
}

[[ $# -eq 1 ]] || usage
[[ "$(id -u)" == 0 ]] || { echo "boots.sh: run this with sudo" >&2; exit 1; }
case "$1" in
  start) start_recording ;;
  show) show_record ;;
  stop) stop_recording ;;
  record) record_this_start ;;
  *) usage ;;
esac
