# shellcheck shell=bash
# Shared by loads.sh and soak.sh: reading the app's status without starting a single process.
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

# Puts a file's first line into LINE, or nothing when it cannot be read.
read_line() {
  LINE=""
  if [[ -r "$1" ]]; then
    read -r LINE < "$1" || true
  fi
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
