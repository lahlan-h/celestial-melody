#!/usr/bin/env bash
# Puts one kind of load on the Pi at a time, so that what is seen on the panel can be put down to it.
#   sudo ./loads.sh quiet <seconds>           nothing: the baseline to compare the others with
#   sudo ./loads.sh spawn <seconds>           starts processes as fast as it can, and does nothing else
#   sudo ./loads.sh wifi <seconds> <url>      downloads the URL over and over to /dev/null in ONE process
#   sudo ./loads.sh sd <seconds>              reads the SD card directly, past the page cache, in ONE process
#   sudo ./loads.sh all <seconds> <url>       quiet, spawn, wifi and sd, one after the other
#
# While a load runs, the app's /api/status is read once a second (without starting processes, see lib.sh)
# and the panel's one-second reports are added up, so every load ends with one line of numbers to set
# beside what you saw. The quiet run is sampled the same way, which keeps the comparison fair.
set -uo pipefail

# shellcheck source=device/acceptance/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

SD_CARD=/dev/mmcblk0
NETWORK_COUNTER=/sys/class/net/wlan0/statistics/rx_bytes

usage() {
  sed -n '2,8s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

stamp() {
  echo "$(printf '%(%H:%M:%S)T' -1) (uptime $(uptime_seconds) s)"
}

# Adds up the panel's reports for the given number of seconds and prints one line.
watch_panel() {
  local seconds="$1" end samples=0 unanswered=0
  local ticks=0 shown=0 late=0 worst=0 longest_repeat=0 faults_first="" faults_last="" value
  end=$(($(uptime_seconds) + seconds))
  while (($(uptime_seconds) < end)); do
    if fetch_status; then
      samples=$((samples + 1))
      value="$(status_number ticks)"; ticks=$((ticks + ${value:-0}))
      value="$(status_number frames_shown)"; shown=$((shown + ${value:-0}))
      value="$(status_number late_ticks)"; late=$((late + ${value:-0}))
      value="$(status_number worst_overrun_us)"; ((${value:-0} > worst)) && worst="$value"
      value="$(status_number longest_repeat_run)"; ((${value:-0} > longest_repeat)) && longest_repeat="$value"
      faults_last="$(status_number major_faults)"
      faults_first="${faults_first:-$faults_last}"
    else
      unanswered=$((unanswered + 1))
    fi
    pause 1
  done
  echo "panel: samples=$samples unanswered=$unanswered ticks=$ticks frames_shown=$shown late_ticks=$late" \
    "worst_overrun_us=$worst longest_repeat_run=$longest_repeat" \
    "major_faults=+$((${faults_last:-0} - ${faults_first:-0}))" \
    "soc_temperature_mc=$(first_line "$SOC_TEMPERATURE_FILE") throttled=$(first_line "$THROTTLE_FLAGS_FILE")"
}

load_quiet() {
  pause "$1"
}

load_spawn() {
  local end started=0
  end=$(($(uptime_seconds) + $1))
  while (($(uptime_seconds) < end)); do
    /bin/true
    started=$((started + 1))
  done
  echo "spawn: started $started processes, $((started / $1)) a second"
}

load_wifi() {
  local seconds="$1" url="$2" arguments=() before after status
  # One curl is given the same URL many times: a download that finishes is followed by the next without
  # a new process. --max-time ends it, which curl reports as exit status 28.
  for ((repeat = 0; repeat < 2000; repeat++)); do
    arguments+=(--output /dev/null "$url")
  done
  before="$(first_line "$NETWORK_COUNTER")"
  curl --silent --show-error --fail --max-time "$seconds" "${arguments[@]}"
  status=$?
  after="$(first_line "$NETWORK_COUNTER")"
  if [[ "$status" != 0 && "$status" != 28 ]]; then
    echo "wifi: curl failed with status $status; this was NOT a full load"
  fi
  echo "wifi: received $(((${after:-0} - ${before:-0}) / 1024 / 1024)) MiB on wlan0," \
    "$(((${after:-0} - ${before:-0}) / 1024 / $1)) KiB a second"
}

load_sd() {
  # iflag=direct reads from the card itself every time; timeout's SIGINT makes dd print its total
  timeout --signal=INT "$1" dd if="$SD_CARD" of=/dev/null bs=1M iflag=direct 2>&1 | sed 's/^/sd: /'
}

run_load() {
  local kind="$1" seconds="$2" url="${3:-}"
  echo
  echo "=== $kind for $seconds s, from $(stamp)"
  watch_panel "$seconds" &
  "load_$kind" "$seconds" "$url"
  wait
  echo "=== $kind ended at $(stamp)"
}

[[ $# -ge 2 && "$2" =~ ^[1-9][0-9]*$ ]] || usage
kind="$1"
seconds="$2"
url="${3:-}"

case "$kind" in
  quiet | spawn | sd | wifi | all) ;;
  *) usage ;;
esac
if [[ "$kind" == wifi || "$kind" == all ]]; then
  [[ -n "$url" ]] || usage
  command -v curl > /dev/null || { echo "loads.sh: curl is not installed" >&2; exit 1; }
fi
if [[ "$kind" == sd || "$kind" == all ]]; then
  [[ -r "$SD_CARD" ]] || { echo "loads.sh: cannot read $SD_CARD; run this with sudo" >&2; exit 1; }
fi

open_pause_pipe
if [[ "$kind" == all ]]; then
  for each in quiet spawn wifi sd; do
    run_load "$each" "$seconds" "$url"
  done
else
  run_load "$kind" "$seconds" "$url"
fi
