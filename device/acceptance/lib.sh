# shellcheck shell=bash
# Shared by the acceptance scripts: asking the app, and reading /proc, without starting a single process.
#
# Starting processes is one of the loads being measured (it is what made refreshes late on the old
# build), so the tools that watch the panel must not do it themselves. Everything here is a bash builtin:
# the clock comes from /proc/uptime, the HTTP request goes through bash's /dev/tcp, numbers are picked
# out of the JSON with a pattern, and waiting is a read with a timeout on a pipe nobody writes to.

STATUS_ADDRESS="${STATUS_ADDRESS:-127.0.0.1:80}"

# Each function that reads something leaves it in a variable of its own instead of printing it: catching
# printed text with $(...) makes bash fork, which is a process started.

# Puts the seconds since boot, whole, into UPTIME. The boot clock does not jump when the Pi first learns
# the time.
read_uptime() {
  read -r UPTIME _ < /proc/uptime
  UPTIME="${UPTIME%.*}"
}

# Opens the pipe that pause reads from. Call once, before the first pause.
open_pause_pipe() {
  local directory
  directory="$(mktemp -d)"
  mkfifo "$directory/pause"
  exec {PAUSE_PIPE}<> "$directory/pause"
  rm -r "$directory"
}

# Waits for the given number of seconds.
pause() {
  read -r -t "$1" -u "$PAUSE_PIPE" _ || true
}

# Sends a request to the app (or to the program at STATUS_ADDRESS) and puts the body of its answer into RESPONSE.
# Fails when there is no answer within 5 seconds, or one that is not a success.
#   request GET /api/status
#   request PATCH /api/settings '{"power":"off"}'
# The app asks no PIN of the Pi itself, so this works whether or not one is set.
request() {
  local method="$1" path="$2" body="${3:-}" connection answer
  RESPONSE=""
  exec {connection}<> "/dev/tcp/${STATUS_ADDRESS%:*}/${STATUS_ADDRESS#*:}" || return 1
  printf '%s %s HTTP/1.0\r\nHost: localhost\r\nX-Celestial: 1\r\nContent-Type: application/json\r\nContent-Length: %d\r\n\r\n%s' \
    "$method" "$path" "${#body}" "$body" >&"$connection"
  # read ends with a non-zero status at the end of the answer, having filled the variable
  IFS= read -r -d '' -t 5 answer <&"$connection" || true
  exec {connection}>&-
  [[ "$answer" == "HTTP/"*" 2"[0-9][0-9]" "* ]] || return 1
  # shellcheck disable=SC2034
  RESPONSE="${answer#*$'\r\n\r\n'}"
}

# Puts the body of GET /api/status into STATUS_JSON. Fails when the app does not answer in 5 seconds.
fetch_status() {
  STATUS_JSON=""
  request GET /api/status || return 1
  STATUS_JSON="$RESPONSE"
}

# Puts the first number stored under a key anywhere in STATUS_JSON into NUMBER, or nothing. The panel's statistics
# keep the names of the panel protocol (late_ticks, worst_overrun_us and so on) wherever the app nests them.
read_number() {
  # shellcheck disable=SC2034
  NUMBER=""
  if [[ "$STATUS_JSON" =~ \"$1\"[[:space:]]*:[[:space:]]*(-?[0-9]+) ]]; then
    # shellcheck disable=SC2034
    NUMBER="${BASH_REMATCH[1]}"
  fi
}

# Puts the first text stored under a key anywhere in STATUS_JSON into TEXT, or nothing.
read_text() {
  # shellcheck disable=SC2034
  TEXT=""
  if [[ "$STATUS_JSON" =~ \"$1\"[[:space:]]*:[[:space:]]*\"([^\"]*)\" ]]; then
    # shellcheck disable=SC2034
    TEXT="${BASH_REMATCH[1]}"
  fi
}

# Whether a key in STATUS_JSON is true.
is_true() {
  [[ "$STATUS_JSON" =~ \"$1\"[[:space:]]*:[[:space:]]*true ]]
}

# Whether the panel is connected and showed new frames in the second it last reported.
is_showing() {
  fetch_status 2> /dev/null && is_true connected && read_number frames_shown && ((${NUMBER:-0} > 0))
}

# The updater gives a new release up when fewer than 95% of a minute's frames came in time (internal/updater/confirm.go).
# Whether the one-second report in STATUS_JSON is under that.
is_below_trial_mark() {
  [[ "$STATUS_JSON" =~ \"answered_ratio\"[[:space:]]*:[[:space:]]*([0-9.]+) ]] || return 1
  [[ ! "${BASH_REMATCH[1]}" =~ ^(1|0\.9[5-9]) ]]
}

# Puts a file's first line into LINE, or nothing when it cannot be read.
read_line() {
  LINE=""
  if [[ -r "$1" ]]; then
    read -r LINE < "$1" || true
  fi
}

# Puts the number that follows a name in a file like /proc/meminfo, /proc/vmstat or /proc/PID/status into NUMBER, or nothing.
read_field() {
  local name value
  # shellcheck disable=SC2034
  NUMBER=""
  [[ -r "$1" ]] || return 0
  while read -r name value _; do
    if [[ "${name%:}" == "$2" ]]; then
      # shellcheck disable=SC2034
      NUMBER="$value"
      return
    fi
  done < "$1" 2> /dev/null
}

# Puts the process ids of the three programs into PANEL_PROCESS, APP_PROCESS and UPDATER_PROCESS, 0 for one that does
# not run. This starts processes, so it is for before and after a measurement.
find_programs() {
  PANEL_PROCESS="$(systemctl show --property=MainPID --value celestial-panel.service 2> /dev/null)"
  APP_PROCESS="$(systemctl show --property=MainPID --value celestial-app.service 2> /dev/null)"
  UPDATER_PROCESS="$(systemctl show --property=MainPID --value celestial-updater.service 2> /dev/null)"
  PANEL_PROCESS="${PANEL_PROCESS:-0}" APP_PROCESS="${APP_PROCESS:-0}" UPDATER_PROCESS="${UPDATER_PROCESS:-0}"
}

# Puts the processor time of a process so far, in hundredths of a second, into MAIN_TIME for its first thread and into
# OTHER_TIME for all the others together, whose number goes into OTHER_THREADS. In the panel program the only other
# thread is the one that refreshes the LEDs.
read_processor_time() {
  local file fields
  MAIN_TIME=0 OTHER_TIME=0 OTHER_THREADS=0
  for file in "/proc/$1/task"/*/stat; do
    read_line "$file"
    [[ -n "$LINE" ]] || continue
    # The name in brackets may hold spaces, so the fields are counted from behind it: user time is then the 12th
    # and system time the 13th
    read -r -a fields <<< "${LINE##*) }"
    if [[ "$file" == "/proc/$1/task/$1/stat" ]]; then
      # shellcheck disable=SC2034
      MAIN_TIME=$((fields[11] + fields[12]))
    else
      OTHER_TIME=$((OTHER_TIME + fields[11] + fields[12]))
      OTHER_THREADS=$((OTHER_THREADS + 1))
    fi
  done 2> /dev/null
}

# Puts what the app is asked to show into KEPT_PATTERN and KEPT_BRIGHTNESS. Fails when it does not answer.
remember_picture() {
  request GET /api/settings || return 1
  STATUS_JSON="$RESPONSE"
  read_text test_pattern; KEPT_PATTERN="$TEXT"
  read_number brightness; KEPT_BRIGHTNESS="$NUMBER"
}

# Shows a test pattern, with a brightness if one is given: show_picture white:100. "clock" is no pattern: the usual pictures.
show_picture() {
  local pattern="${1%%:*}" brightness=""
  [[ "$1" == *:* ]] && brightness=",\"brightness\":${1#*:}"
  [[ "$pattern" == clock ]] && pattern=""
  request POST /api/display "{\"scene\":\"$pattern\"$brightness}"
}

restore_picture() {
  if [[ -n "${KEPT_BRIGHTNESS:-}" ]]; then
    show_picture "${KEPT_PATTERN:-clock}:$KEPT_BRIGHTNESS" ||
      echo "the picture could not be put back: choose it again on http://celestial.local/console" >&2
  fi
}

# Notes one answer for the list that print_verdicts prints: verdict good|BAD|note "<what>".
#   good  as wanted      BAD  look it up in README.md, by the words       note  for the record, neither good nor bad
VERDICTS=()
verdict() {
  VERDICTS+=("$(printf '%-5s %s' "$1" "$2")")
}

# verdict_if "<what is wanted>" "<what was found>" <a command that succeeds when it is as wanted>
verdict_if() {
  local wanted="$1" found="$2"
  shift 2
  if "$@"; then
    verdict good "$wanted: $found"
  else
    verdict BAD "$wanted: $found"
  fi
}

print_verdicts() {
  local bad
  echo
  echo "=== VERDICTS (README.md says what to do about each BAD)"
  printf '%s\n' "${VERDICTS[@]}"
  bad="$(printf '%s\n' "${VERDICTS[@]}" | grep -c '^BAD')"
  echo "=== $bad BAD"
}

# Read by the scripts that source this file
# shellcheck disable=SC2034
SOC_TEMPERATURE_FILE=/sys/class/thermal/thermal_zone0/temp
# 1 while the 5 V supply is too low, 0 while it is not. The kernel's rpi_volt sensor is the only one of the
# firmware's throttle flags that Raspberry Pi kernels since 6.12 publish in a file.
# shellcheck disable=SC2034
UNDER_VOLTAGE_FILE=""
for sensor in /sys/class/hwmon/hwmon*; do
  read_line "$sensor/name"
  if [[ "$LINE" == rpi_volt ]]; then
    # shellcheck disable=SC2034
    UNDER_VOLTAGE_FILE="$sensor/in0_lcrit_alarm"
  fi
done
