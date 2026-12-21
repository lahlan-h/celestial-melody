#!/usr/bin/env bash
# Prints the Pi's vital signs once a second, with the kernel's log as it is written, until stopped. Run
# beside a test with its output kept on the Mac: if the Pi restarts mid-test, as it did during the first
# refresh-rate sweep, the last lines say what it was doing. It changes nothing and needs no sudo.
#   ssh pi@celestial.local celestial-melody-diagnostics/watch.sh > diagnostics/results/watch.txt
set -uo pipefail

journalctl -k -f -n 0 -o short-precise --no-pager 2>&1 | sed -u 's/^/KERNEL /' &
trap 'kill %1 2>/dev/null' EXIT

while true; do
  waiting="$(ps -eo state,comm | awk '$1 == "D" { printf "%s,", $2 }')"
  echo "$(date +%T.%N | cut -c1-12)" \
    "up=$(cut -d. -f1 /proc/uptime)s" \
    "load=$(cut -d' ' -f1 /proc/loadavg)" \
    "temp=$(($(cat /sys/class/thermal/thermal_zone0/temp) / 1000))C" \
    "free=$(awk '/MemAvailable/ { print int($2 / 1024) }' /proc/meminfo)MB" \
    "pressure cpu=$(awk '/some/ { print $2 }' /proc/pressure/cpu | cut -d= -f2)" \
    "io=$(awk '/some/ { print $2 }' /proc/pressure/io | cut -d= -f2)" \
    "pid1=$(cut -d' ' -f3 /proc/1/stat)" \
    "stuck-on-io=[$waiting]"
  sleep 1
done
