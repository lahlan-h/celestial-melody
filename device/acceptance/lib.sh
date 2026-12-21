# shellcheck shell=bash
# Shared by loads.sh and soak.sh: reading the app's status without starting a single process.
#
# Starting processes is one of the loads being measured (it is what made refreshes late on the old
# build), so the tools that watch the panel must not do it themselves. Everything here is a bash builtin:
# the clock comes from /proc/uptime, the HTTP request goes through bash's /dev/tcp, numbers are picked
# out of the JSON with a pattern, and waiting is a read with a timeout on a pipe nobody writes to.

STATUS_ADDRESS="${STATUS_ADDRESS:-127.0.0.1:80}"

# Seconds since boot, whole. The boot clock does not jump when the Pi first learns the time.
uptime_seconds() {
  local uptime
  read -r uptime _ < /proc/uptime
  echo "${uptime%.*}"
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

# Puts the body of GET /api/status into STATUS_JSON. Fails when the app does not answer in 5 seconds.
fetch_status() {
  local connection response
  STATUS_JSON=""
  exec {connection}<> "/dev/tcp/${STATUS_ADDRESS%:*}/${STATUS_ADDRESS#*:}" || return 1
  printf 'GET /api/status HTTP/1.0\r\nHost: localhost\r\n\r\n' >&"$connection"
  # read ends with a non-zero status at the end of the answer, having filled the variable
  IFS= read -r -d '' -t 5 response <&"$connection" || true
  exec {connection}>&-
  [[ "$response" == "HTTP/"*" 200 "* ]] || return 1
  STATUS_JSON="${response#*$'\r\n\r\n'}"
}

# Prints the first number stored under a key anywhere in STATUS_JSON, or nothing. The panel's statistics
# keep the names of the panel protocol (late_ticks, worst_overrun_us and so on) wherever the app nests them.
status_number() {
  if [[ "$STATUS_JSON" =~ \"$1\"[[:space:]]*:[[:space:]]*(-?[0-9]+) ]]; then
    echo "${BASH_REMATCH[1]}"
  fi
}

# Prints a file's first line, or nothing when it cannot be read.
first_line() {
  local line=""
  if [[ -r "$1" ]]; then
    read -r line < "$1" || true
  fi
  echo "$line"
}

# Read by the scripts that source this file
# shellcheck disable=SC2034
SOC_TEMPERATURE_FILE=/sys/class/thermal/thermal_zone0/temp
# shellcheck disable=SC2034
THROTTLE_FLAGS_FILE=/sys/devices/platform/soc/soc:firmware/get_throttled
