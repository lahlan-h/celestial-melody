#!/usr/bin/env bash
# Samples the app's /api/status once a minute and prints one CSV line per sample.
#   ./soak.sh <minutes> [host:port]         (default 127.0.0.1:80)
# Run it on the Pi; no sudo needed. Keep the output on the laptop:
#   ssh pi@celestial.local celestial-install/device/acceptance/soak.sh 1440 | tee soak.csv
#
# The panel's numbers are its latest one-second report (see panel/PROTOCOL.md, STATS): a sample a minute
# sees one second in sixty. major_faults is a running total. The temperature and under-voltage columns are
# read straight from the kernel, so they are there even when the app is not.
# The last column is the SoC temperature now minus ten samples ago: the thermal soak ends when it stays
# under 500 (0.5 degrees C in ten minutes).
set -uo pipefail

# shellcheck source=device/acceptance/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

if [[ $# -lt 1 || ! "$1" =~ ^[1-9][0-9]*$ ]]; then
  echo "usage: soak.sh <minutes> [host:port]" >&2
  exit 2
fi
minutes="$1"
STATUS_ADDRESS="${2:-$STATUS_ADDRESS}"

PANEL_KEYS=(ticks frames_shown late_ticks worst_overrun_us overrun_sum_us longest_repeat_run major_faults temperature_mc)

open_pause_pipe
read_uptime
start="$UPTIME"
recent_temperatures=()

echo "sample,uptime_s,time,app,ticks,frames_shown,late_ticks,worst_overrun_us,overrun_sum_us,longest_repeat_run,major_faults,panel_temperature_mc,soc_temperature_mc,under_voltage,soc_change_10min_mc"

for ((sample = 0; sample <= minutes; sample++)); do
  # Each sample is due on the minute from the start, so the time a sample takes does not add up
  due=$((start + sample * 60))
  read_uptime
  if ((due > UPTIME)); then
    pause $((due - UPTIME))
    read_uptime
  fi

  printf -v line '%s,%s,%(%Y-%m-%dT%H:%M:%S)T' "$sample" "$UPTIME" -1
  if fetch_status; then
    line+=",ok"
    for key in "${PANEL_KEYS[@]}"; do
      read_number "$key"
      line+=",$NUMBER"
    done
  else
    line+=",no answer,,,,,,,,"
  fi

  read_line "$SOC_TEMPERATURE_FILE"
  temperature="$LINE"
  change=""
  recent_temperatures+=("$temperature")
  if ((${#recent_temperatures[@]} > 10)) && [[ -n "$temperature" && -n "${recent_temperatures[0]}" ]]; then
    change=$((temperature - recent_temperatures[0]))
    recent_temperatures=("${recent_temperatures[@]:1}")
  fi
  read_line "$UNDER_VOLTAGE_FILE"
  echo "$line,$temperature,$LINE,$change"
done
