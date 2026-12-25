#!/usr/bin/env bash
# Restarts the panel and the app over and over with the kernel's messages printed as they come, to try
# to bring back the old resets (the SD card going silent while the display was stopped and started).
#   sudo ./cycle.sh <count>
# Run it over SSH with the output kept on the laptop, so that if the Pi resets, the last kernel messages
# and the number of the cycle are on the laptop's screen and in the file:
#   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/cycle.sh 50 | tee cycle.log
set -uo pipefail

UNITS=(celestial-panel.service celestial-app.service)
SECONDS_RUNNING=10

if [[ $# -ne 1 || ! "$1" =~ ^[1-9][0-9]*$ ]]; then
  echo "usage: sudo cycle.sh <count>" >&2
  exit 2
fi
count="$1"
[[ "$(id -u)" == 0 ]] || { echo "cycle.sh: run this with sudo" >&2; exit 1; }

journalctl --dmesg --follow --lines=0 --output=short-precise &
kernel_log=$!
trap 'kill "$kernel_log" 2> /dev/null' EXIT

failures=0
for ((cycle = 1; cycle <= count; cycle++)); do
  echo "=== cycle $cycle of $count at $(date +%H:%M:%S), uptime $(cut -d ' ' -f 1 /proc/uptime) s"
  # Restarting by hand counts towards the units' start limits; without this the app's limit of five
  # starts in ten minutes would be reached, and the selector would take the release for a broken one
  systemctl reset-failed "${UNITS[@]}" 2> /dev/null
  if ! systemctl restart "${UNITS[@]}"; then
    echo "=== cycle $cycle: the restart FAILED"
    failures=$((failures + 1))
  fi
  sleep "$SECONDS_RUNNING"
  for unit in "${UNITS[@]}"; do
    state="$(systemctl is-active "$unit")"
    if [[ "$state" != active ]]; then
      echo "=== cycle $cycle: $unit is $state after $SECONDS_RUNNING s"
      failures=$((failures + 1))
    fi
  done
done

systemctl reset-failed "${UNITS[@]}" 2> /dev/null
echo "=== done: $count cycles, $failures failures, uptime $(cut -d ' ' -f 1 /proc/uptime) s"
echo "=== reset cause as the firmware reports it: $(vcgencmd get_rsts 2> /dev/null || echo unavailable)"
[[ "$failures" == 0 ]]
