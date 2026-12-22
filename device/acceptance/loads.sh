#!/usr/bin/env bash
# Puts one kind of load on the Pi at a time, so that what is seen on the panel can be put down to it.
#   sudo ./loads.sh quiet <seconds>           nothing: the baseline to compare the others with
#   sudo ./loads.sh spawn <seconds>           starts processes as fast as it can, and does nothing else
#   sudo ./loads.sh wifi <seconds> <url>      downloads the URL over and over to /dev/null in ONE process
#   sudo ./loads.sh sd <seconds>              reads the SD card directly, past the page cache, in ONE process
#
# While a load runs, the app's /api/status is read once a second (without starting processes, see lib.sh)
# and the panel's one-second reports are added up, so every load ends with two lines of numbers to set
# beside what you saw: "panel:" is how the picture did, "cost:" what it took. The quiet run is sampled the
# same way, which keeps the comparison fair.
set -uo pipefail

# shellcheck source=device/acceptance/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

SD_CARD=/dev/mmcblk0
NETWORK_COUNTER=/sys/class/net/wlan0/statistics/rx_bytes

usage() {
  sed -n '2,7s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

stamp() {
  read_uptime
  printf '%(%H:%M:%S)T (uptime %s s)\n' -1 "$UPTIME"
}

# The share of one core that this much processor time (hundredths of a second) was over a number of seconds, with one
# decimal, into SHARE. A program that was started again meanwhile has no such number: its first process is gone.
share_of_core() {
  local tenths=$(($1 * 10 / $2))
  if (($1 < 0)); then
    SHARE=restarted
    return
  fi
  SHARE="$((tenths / 10)).$((tenths % 10))%"
}

# Adds up the panel's reports for the given number of seconds and prints two lines.
watch_panel() {
  local seconds="$1" start end samples=0 unanswered=0 below=0
  local ticks=0 shown=0 late=0 worst=0 longest_repeat=0 faults_first="" faults_last="" first_temperature temperature hottest=0
  local least_memory="" lowest_cap=100
  local refresh_before panel_before app_before app_cpu refresh_cpu panel_cpu updater_before

  read_processor_time "$PANEL_PROCESS"; panel_before="$MAIN_TIME" refresh_before="$OTHER_TIME"
  read_processor_time "$APP_PROCESS"; app_before=$((MAIN_TIME + OTHER_TIME))
  read_processor_time "$UPDATER_PROCESS"; updater_before=$((MAIN_TIME + OTHER_TIME))
  read_line "$SOC_TEMPERATURE_FILE"; first_temperature="$LINE"

  read_uptime
  start="$UPTIME"
  end=$((UPTIME + seconds))
  while ((UPTIME < end)); do
    if fetch_status; then
      samples=$((samples + 1))
      read_number ticks; ticks=$((ticks + ${NUMBER:-0}))
      read_number frames_shown; shown=$((shown + ${NUMBER:-0}))
      read_number late_ticks; late=$((late + ${NUMBER:-0}))
      read_number worst_overrun_us; ((${NUMBER:-0} > worst)) && worst="$NUMBER"
      read_number longest_repeat_run; ((${NUMBER:-0} > longest_repeat)) && longest_repeat="$NUMBER"
      read_number major_faults
      faults_last="$NUMBER"
      faults_first="${faults_first:-$faults_last}"
      is_below_trial_mark && below=$((below + 1))
      read_number brightness_cap_percent; ((${NUMBER:-100} < lowest_cap)) && lowest_cap="$NUMBER"
    else
      unanswered=$((unanswered + 1))
    fi
    read_line "$SOC_TEMPERATURE_FILE"; ((${LINE:-0} > hottest)) && hottest="$LINE"
    read_field /proc/meminfo MemAvailable
    [[ -z "$least_memory" ]] || ((${NUMBER:-0} < least_memory)) && least_memory="$NUMBER"
    pause 1
    read_uptime
  done
  seconds=$((UPTIME - start))
  read_line "$SOC_TEMPERATURE_FILE"
  temperature="$LINE"
  read_line "$UNDER_VOLTAGE_FILE"
  echo "panel: samples=$samples unanswered=$unanswered ticks=$ticks frames_shown=$shown late_ticks=$late" \
    "worst_overrun_us=$worst longest_repeat_run=$longest_repeat" \
    "major_faults=+$((${faults_last:-0} - ${faults_first:-0}))" \
    "soc_temperature_mc=$temperature under_voltage=$LINE seconds_under_95_percent=$below"

  read_processor_time "$PANEL_PROCESS"
  share_of_core $((OTHER_TIME - refresh_before)) "$seconds"; refresh_cpu="$SHARE"
  share_of_core $((MAIN_TIME - panel_before)) "$seconds"; panel_cpu="$SHARE"
  read_processor_time "$APP_PROCESS"
  share_of_core $((MAIN_TIME + OTHER_TIME - app_before)) "$seconds"; app_cpu="$SHARE"
  read_processor_time "$UPDATER_PROCESS"
  share_of_core $((MAIN_TIME + OTHER_TIME - updater_before)) "$seconds"
  read_field "/proc/$APP_PROCESS/status" VmHWM
  echo "cost: refresh_thread=$refresh_cpu panel_other=$panel_cpu app=$app_cpu updater=$SHARE (of one core)" \
    "app_peak_memory_kb=$NUMBER least_memory_available_kb=$least_memory" \
    "temperature_from_mc=$first_temperature temperature_highest_mc=$hottest brightness_cap_lowest=$lowest_cap"
}

load_quiet() {
  pause "$1"
}

load_spawn() {
  local end started=0
  read_uptime
  end=$((UPTIME + $1))
  while ((UPTIME < end)); do
    /bin/true
    started=$((started + 1))
    read_uptime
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
  read_line "$NETWORK_COUNTER"
  before="$LINE"
  curl --silent --show-error --fail --max-time "$seconds" "${arguments[@]}"
  status=$?
  read_line "$NETWORK_COUNTER"
  after="$LINE"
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
  quiet | spawn | sd | wifi) ;;
  *) usage ;;
esac
if [[ "$kind" == wifi ]]; then
  [[ -n "$url" ]] || usage
  command -v curl > /dev/null || { echo "loads.sh: curl is not installed" >&2; exit 1; }
fi
if [[ "$kind" == sd ]]; then
  [[ -r "$SD_CARD" ]] || { echo "loads.sh: cannot read $SD_CARD; run this with sudo" >&2; exit 1; }
fi

open_pause_pipe
find_programs
run_load "$kind" "$seconds" "$url"
