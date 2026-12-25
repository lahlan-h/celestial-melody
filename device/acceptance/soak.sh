#!/usr/bin/env bash
# Samples the app's /api/status once a minute, prints one CSV line per sample, and at the end says what the
# whole time did to the Pi: heat, restarts, memory, and what was written to the SD card.
#   sudo ./soak.sh <minutes> [--show=<picture>[:<brightness>]] [--until-settled]
#     --show           shows a test pattern for the time of the run and then puts back what was there;
#                      clock:60 is the usual pictures at brightness 60
#     --until-settled  ends early, once the temperature has settled
# Run it on the Pi and keep the output on the laptop. Ctrl-C ends it early, with everything the end has to say:
#   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/soak.sh 1440 | tee soak.csv
# Without sudo it still runs; which files were written, and the kernel's messages, may then be missing.
#
# The panel's numbers are its latest one-second report (see panel/PROTOCOL.md, STATS): a sample a minute
# sees one second in sixty. major_faults is a running total. The temperature and under-voltage columns are
# read straight from the kernel, so they are there even when the app is not.
# The last column is the SoC temperature now minus ten samples ago: the temperature has settled when that
# stays under 500 (0.5 degrees C in ten minutes) for three samples in a row.
set -uo pipefail

# shellcheck source=device/acceptance/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# The SD card, or the disk that stands in for it where these scripts are tested
DISK="${DISK:-mmcblk0}"
CLOCK_FILE=/var/lib/systemd/timesync/clock
CRASH_DIRECTORY=/var/lib/systemd/pstore
PANEL_KEYS=(ticks frames_shown late_ticks worst_overrun_us overrun_sum_us longest_repeat_run major_faults temperature_mc brightness_cap_percent)
SETTLED_MC=500
UNITS=(celestial-panel.service celestial-app.service celestial-updater.service)

usage() {
  sed -n '2,8s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

minutes=""
picture=""
until_settled=no
for argument in "$@"; do
  case "$argument" in
    --show=?*) picture="${argument#*=}" ;;
    --until-settled) until_settled=yes ;;
    *) [[ -z "$minutes" && "$argument" =~ ^[1-9][0-9]*$ ]] || usage; minutes="$argument" ;;
  esac
done
[[ -n "$minutes" ]] || usage

# Puts the sectors of 512 bytes written to the disk since the Pi started into WRITTEN
read_written() {
  local fields
  WRITTEN=0
  while read -r -a fields; do
    [[ "${fields[2]}" == "$DISK" ]] && WRITTEN="${fields[9]}"
  done < /proc/diskstats
}

restarts() {
  systemctl show --property=NRestarts --value "${UNITS[@]}" 2> /dev/null | grep . | tr '\n' ' '
}

crash_logs() {
  find "$CRASH_DIRECTORY" -type f 2> /dev/null | wc -l
}

clock_file_time() {
  stat -c %y "$CLOCK_FILE" 2> /dev/null || echo "there is no such file"
}

report() {
  local passed written_kib swapped_in ended_restarts killed trouble process name
  # Once only, also when Ctrl-C comes twice
  trap '' INT TERM HUP
  trap - EXIT
  read_uptime
  read_written
  passed=$((UPTIME - start))
  ((passed > 0)) || passed=1
  written_kib=$(((WRITTEN - first_written) / 2))
  read_field /proc/vmstat pswpin; swapped_in=$((${NUMBER:-0} - first_swapped_in))
  read_field /proc/vmstat oom_kill; killed=$((${NUMBER:-0} - first_killed))
  ended_restarts="$(restarts)"

  echo
  echo "=== at the end, after $((passed / 60)) min $((passed % 60)) s"
  echo "written to $DISK: $written_kib KiB, which is $((written_kib * 3600 / passed)) KiB an hour"
  echo "files on the system written in that time (the data filesystem is listed after it):"
  # NetworkManager names a file after the network, which is nobody's business
  find / -xdev -type f -mmin "-$((passed / 60 + 1))" -not -path '/proc/*' 2> /dev/null | head -n 20 |
    sed -E 's/^/  /; s|(system-connections/).*|\1(a network)|'
  find /data -xdev -type f -mmin "-$((passed / 60 + 1))" 2> /dev/null | head -n 20 | sed 's/^/  /'
  echo "the clock file $CLOCK_FILE was written at: $first_clock_file at the start, $(clock_file_time) now"
  journalctl --disk-usage 2>&1
  free -m
  find_programs
  for name in PANEL APP UPDATER; do
    process="${name}_PROCESS"
    echo "$name: $(grep -E '^(VmRSS|VmHWM|VmLck):' "/proc/${!process}/status" 2> /dev/null | tr -s '\t\n ' ' ')"
  done
  trouble="$(journalctl --dmesg --no-pager 2> /dev/null |
    grep -i -E 'voltage|out of memory|oom-kill|mmc[0-9].*(error|timeout|timed out)|I/O error|blocked for more|EXT4-fs (error|warning)' | tail -n 20)"
  echo "the kernel's complaints in this boot:"
  echo "${trouble:-  none}"

  verdict_if "the app answered every sample" "$unanswered without an answer" test "$unanswered" = 0
  verdict_if "nothing was restarted (panel app updater)" "$first_restarts-> $ended_restarts" \
    test "$first_restarts" = "$ended_restarts"
  verdict_if "never three frames in a row repeated" "longest run $longest_repeat" test "$longest_repeat" -lt 3
  verdict_if "the panel never waited for the SD card" "major faults +$((${last_faults:-0} - ${first_faults:-0}))" \
    test "${first_faults:-0}" = "${last_faults:-0}"
  verdict_if "nothing was killed for memory" "$killed" test "$killed" = 0
  verdict_if "no new crash log" "$first_crash_logs -> $(crash_logs)" test "$first_crash_logs" = "$(crash_logs)"
  verdict_if "brightness never held back by heat" "lowest cap $lowest_cap%" test "$lowest_cap" = 100
  verdict note "highest temperature: $((hottest / 1000)) C; $settled"
  verdict note "swapped in: $swapped_in pages; least memory available: $((${least_memory:-0} / 1024)) MB"
  verdict note "written to the card: $((written_kib * 3600 / passed)) KiB an hour"
  verdict note "samples with under-voltage: $sagged (0 proves nothing: the board may have no detector)"
  print_verdicts
}

open_pause_pipe
if [[ -n "$picture" ]]; then
  remember_picture || { echo "soak.sh: the app does not answer" >&2; exit 1; }
  show_picture "$picture" || { echo "soak.sh: the app does not show \"$picture\"" >&2; exit 1; }
fi

read_uptime; start="$UPTIME"
read_written; first_written="$WRITTEN"
read_field /proc/vmstat pswpin; first_swapped_in="${NUMBER:-0}"
read_field /proc/vmstat oom_kill; first_killed="${NUMBER:-0}"
first_restarts="$(restarts)"
first_crash_logs="$(crash_logs)"
first_clock_file="$(clock_file_time)"
unanswered=0 longest_repeat=0 first_faults="" last_faults="" lowest_cap=100 hottest=0 least_memory="" sagged=0
settled="it had not settled" calm=0
recent_temperatures=()
trap 'exit 0' INT TERM HUP
trap 'restore_picture; report' EXIT

echo "sample,uptime_s,time,app,ticks,frames_shown,late_ticks,worst_overrun_us,overrun_sum_us,longest_repeat_run,major_faults,panel_temperature_mc,brightness_cap_percent,soc_temperature_mc,under_voltage,memory_available_kb,soc_change_10min_mc"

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
      case "$key" in
        longest_repeat_run) ((${NUMBER:-0} > longest_repeat)) && longest_repeat="$NUMBER" ;;
        major_faults) last_faults="$NUMBER" first_faults="${first_faults:-$NUMBER}" ;;
        brightness_cap_percent) ((${NUMBER:-100} < lowest_cap)) && lowest_cap="$NUMBER" ;;
      esac
    done
  else
    line+=",no answer,,,,,,,,,"
    unanswered=$((unanswered + 1))
  fi

  read_field /proc/meminfo MemAvailable
  memory="$NUMBER"
  [[ -z "$least_memory" ]] || ((memory < least_memory)) && least_memory="$memory"
  read_line "$SOC_TEMPERATURE_FILE"
  temperature="$LINE"
  ((${temperature:-0} > hottest)) && hottest="$temperature"
  change=""
  recent_temperatures+=("$temperature")
  if ((${#recent_temperatures[@]} > 10)) && [[ -n "$temperature" && -n "${recent_temperatures[0]}" ]]; then
    change=$((temperature - recent_temperatures[0]))
    recent_temperatures=("${recent_temperatures[@]:1}")
    if ((change < SETTLED_MC)); then calm=$((calm + 1)); else calm=0; fi
  fi
  read_line "$UNDER_VOLTAGE_FILE"
  [[ "$LINE" == 1 ]] && sagged=$((sagged + 1))
  echo "$line,$temperature,$LINE,$memory,$change"

  if ((calm == 3)); then
    settled="it had settled at $((temperature / 1000)) C by minute $sample"
    if [[ "$until_settled" == yes ]]; then
      echo "=== $settled"
      break
    fi
  fi
done
