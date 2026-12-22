#!/usr/bin/env bash
# Makes one thing go wrong on purpose and times how the display gets over it. Everything is as before afterwards.
#   sudo ./faults.sh panel   stops the panel program in its tracks, as hardware that no longer answers would
#   sudo ./faults.sh app     kills the app while the picture is up
#   sudo ./faults.sh dark    switches the display off, kills the app while it is dark, and switches it on again
# Watch the panel meanwhile: what it shows is half of each answer.
set -uo pipefail

# shellcheck source=device/acceptance/lib.sh
source "$(dirname "${BASH_SOURCE[0]}")/lib.sh"

# The app switches the panel off for good (which stops the refresh thread) after 30 s of darkness
# (panelOffAfter in internal/app/display.go)
SECONDS_TO_GO_OFF=45
SECONDS_IN_THE_DARK=40

usage() {
  sed -n '2,6s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

# Waits until a command succeeds and puts the seconds that took into TOOK. Fails after the given number of seconds.
#   wait_for <seconds> <command...>
wait_for() {
  local limit="$1" began
  shift
  read_uptime
  began="$UPTIME"
  until "$@"; do
    read_uptime
    TOOK=$((UPTIME - began))
    ((TOOK < limit)) || return 1
    pause 0.5
  done
  read_uptime
  TOOK=$((UPTIME - began))
}

is_panel_new() {
  find_programs
  [[ "$PANEL_PROCESS" != 0 && "$PANEL_PROCESS" != "$old_panel" ]] && is_showing
}

is_app_new() {
  find_programs
  [[ "$APP_PROCESS" != 0 && "$APP_PROCESS" != "$old_app" ]] && fetch_status 2> /dev/null
}

is_refreshing() {
  find_programs
  read_processor_time "$PANEL_PROCESS"
  ((OTHER_THREADS > 0))
}

is_dark() { ! is_refreshing; }

switch_display() {
  request PATCH /api/settings "{\"power\":\"$1\"}"
}

fault_panel() {
  echo "the panel program is stopped now: the picture stands still or goes dark"
  kill -STOP "$old_panel"
  if wait_for 60 is_panel_new; then
    verdict_if "the picture is back within about 20 s of the panel hanging" "$TOOK s" test "$TOOK" -le 25
  else
    verdict BAD "the picture is back within about 20 s of the panel hanging: not within 60 s"
    kill -CONT "$old_panel" 2> /dev/null
  fi
  verdict_if "the app was not restarted for it" "$old_app -> $APP_PROCESS" test "$old_app" = "$APP_PROCESS"
  journalctl --unit=celestial-panel.service --since=-2min --no-pager --output=short-monotonic | tail -n 12
}

fault_app() {
  echo "the app is killed now: the last picture stands until it is back"
  kill -KILL "$old_app"
  wait_for 60 is_app_new
  verdict_if "the app is back" "$TOOK s" is_app_new
  verdict_if "the panel program ran on" "$old_panel -> $PANEL_PROCESS" test "$old_panel" = "$PANEL_PROCESS"
}

fault_dark() {
  local warm lit=0
  request GET /api/settings || return 1
  STATUS_JSON="$RESPONSE"
  read_text power
  # Global, because the trap runs once this function is over
  KEPT_POWER="${TEXT:-on}"
  # Whatever happens from here on, the display ends as it was
  trap 'switch_display "$KEPT_POWER"' EXIT
  read_line "$SOC_TEMPERATURE_FILE"; warm="$LINE"

  switch_display off
  echo "the display is switched off: it must be dark now, and stay dark until this says otherwise"
  pause "$SECONDS_TO_GO_OFF"
  verdict_if "switched off, the panel stops refreshing" "$(threads_now)" is_dark

  find_programs
  old_app="$APP_PROCESS"
  kill -KILL "$old_app"
  echo "the app has been killed in the dark"
  read_uptime
  end=$((UPTIME + SECONDS_IN_THE_DARK))
  while ((UPTIME < end)); do
    is_refreshing && lit=$((lit + 1))
    pause 1
    read_uptime
  done
  verdict_if "an app that restarts in the dark does not light the panel" "$lit looks found it refreshing" test "$lit" = 0
  verdict_if "the app is back" "process $old_app -> $APP_PROCESS" is_app_new
  read_line "$SOC_TEMPERATURE_FILE"
  verdict note "temperature while dark: $((${warm:-0} / 1000)) C before, $((${LINE:-0} / 1000)) C after"

  old_panel="$PANEL_PROCESS"
  switch_display on
  echo "the display is switched on again"
  wait_for 30 is_refreshing
  verdict_if "switched on, the panel refreshes again within about 5 s" "$TOOK s" test "$TOOK" -le 5
}

threads_now() {
  read_processor_time "$PANEL_PROCESS"
  echo "$OTHER_THREADS refresh threads"
}

[[ $# -eq 1 && "$1" =~ ^(panel|app|dark)$ ]] || usage
[[ "$(id -u)" == 0 ]] || { echo "faults.sh: run this with sudo" >&2; exit 1; }

open_pause_pipe
find_programs
old_panel="$PANEL_PROCESS" old_app="$APP_PROCESS"
if [[ "$old_panel" == 0 || "$old_app" == 0 ]]; then
  echo "faults.sh: the panel or the app is not running; nothing was done" >&2
  exit 1
fi
trap 'exit 1' INT TERM HUP
# A kill counts towards the units' start limits, at which the selector takes the release for a broken one
systemctl reset-failed celestial-panel.service celestial-app.service 2> /dev/null
"fault_$1"
systemctl reset-failed celestial-panel.service celestial-app.service 2> /dev/null
print_verdicts
