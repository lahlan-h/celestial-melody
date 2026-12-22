#!/usr/bin/env bash
# Runs the conditions of a comparison in an order it keeps to itself, asks for a rating after each, and
# only then says which was which. That is what "rated blind" means in README.md, done by one person.
#   sudo ./blind.sh [--pictures=<picture>[:<brightness>],...] panel <rounds> <seconds> "<panel flags>" "<panel flags>" [...]
#   sudo ./blind.sh [--pictures=<picture>[:<brightness>],...] loads <rounds> <seconds> <url>
#
#   panel  compares settings of the panel program on a quiet Pi. Each trial restarts the panel with one of
#          the given sets of flags (through a systemd drop-in in /run, gone at the next restart of the Pi).
#   loads  compares the loads of loads.sh (quiet, spawn, wifi, sd) with the panel as it is.
# With pictures (test patterns) named it does all of that for one after the other, and at the end puts back what
# was showing; without, it leaves the picture alone. Every condition comes up once per round, shuffled. During a
# trial the panel's numbers are collected as loads.sh does; they are printed at the end beside the ratings, never
# before. Ctrl-C ends it early, with what has been rated so far.
#
# Example, over SSH with the result kept on the laptop:
#   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/blind.sh --pictures=grey,scroll panel 2 20 \
#     '"--refresh-hz=150 --refreshes-per-frame=5"' '"--refresh-hz=120 --refreshes-per-frame=4"' | tee blind.txt
set -uo pipefail

ACCEPTANCE_DIRECTORY="$(dirname "${BASH_SOURCE[0]}")"
SETTINGS_FILE=/etc/celestial/device.env
DROP_IN_DIRECTORY=/run/systemd/system/celestial-panel.service.d
DROP_IN="$DROP_IN_DIRECTORY/blind-trial.conf"
# The panel needs a moment to start the matrix and the app to connect to it again
SECONDS_TO_SETTLE=5

# shellcheck source=device/acceptance/lib.sh
source "$ACCEPTANCE_DIRECTORY/lib.sh"

usage() {
  sed -n '2,14s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
}

restart_panel_with() {
  mkdir -p "$DROP_IN_DIRECTORY"
  printf '[Service]\nEnvironment="CELESTIAL_PANEL_ARGS=%s"\n' "$1" > "$DROP_IN"
  systemctl daemon-reload
  systemctl restart celestial-panel.service
  sleep "$SECONDS_TO_SETTLE"
}

restore_panel() {
  if [[ -e "$DROP_IN" ]]; then
    rm -f "$DROP_IN"
    rmdir "$DROP_IN_DIRECTORY" 2> /dev/null
    systemctl daemon-reload
    systemctl restart celestial-panel.service
    echo "the panel is back on its usual settings"
  fi
}

pictures=(as-it-is)
if [[ "${1:-}" == --pictures=?* ]]; then
  IFS=, read -r -a pictures <<< "${1#*=}"
  shift
fi
[[ $# -ge 4 && "$2" =~ ^[1-9][0-9]*$ && "$3" =~ ^[1-9][0-9]*$ ]] || usage
mode="$1"
rounds="$2"
seconds="$3"
shift 3
url=""
case "$mode" in
  panel)
    [[ $# -ge 2 ]] || usage
    conditions=("$@")
    # A value in device.env would win over the drop-in, and every trial would show the same thing
    if grep -q '^CELESTIAL_PANEL_ARGS=' "$SETTINGS_FILE" 2> /dev/null; then
      echo "blind.sh: $SETTINGS_FILE sets CELESTIAL_PANEL_ARGS; comment it out for this comparison" >&2
      exit 1
    fi
    ;;
  loads)
    [[ $# -eq 1 ]] || usage
    url="$1"
    conditions=(quiet spawn wifi sd)
    ;;
  *) usage ;;
esac
[[ "$(id -u)" == 0 ]] || { echo "blind.sh: run this with sudo" >&2; exit 1; }

total=$((rounds * ${#conditions[@]} * ${#pictures[@]}))
trial=0
results=()

finish() {
  restore_panel
  restore_picture
  echo
  echo "=== what each trial was"
  ((${#results[@]} == 0)) || printf '%s\n' "${results[@]}"
}
trap 'exit 1' INT TERM HUP
if [[ "${pictures[0]}" != as-it-is ]]; then
  remember_picture || { echo "blind.sh: the app does not answer" >&2; exit 1; }
fi
trap finish EXIT

for picture in "${pictures[@]}"; do
  if [[ "$picture" != as-it-is ]]; then
    show_picture "$picture" || { echo "blind.sh: the app does not show \"$picture\"" >&2; exit 1; }
    echo "the picture is now: $picture"
  fi
  for ((round = 1; round <= rounds; round++)); do
    mapfile -t order < <(shuf --echo -- "${!conditions[@]}")
    for index in "${order[@]}"; do
      trial=$((trial + 1))
      condition="${conditions[index]}"
      load="$condition"
      if [[ "$mode" == panel ]]; then
        restart_panel_with "$condition"
        load=quiet
      fi
      echo "trial $trial of $total: watch the panel for $seconds seconds"
      output="$("$ACCEPTANCE_DIRECTORY/loads.sh" "$load" "$seconds" "$url" 2>&1)"
      rating=""
      until [[ "$rating" =~ ^[1-5]$ ]]; do
        echo -n "  your rating, 1 (plainly disturbed) to 5 (nothing to fault): "
        # At the end of the input (a closed terminal) the trial is recorded as unrated
        read -r rating || { rating="-"; break; }
      done
      label="${condition:-(no flags)}"
      [[ "$picture" == as-it-is ]] || label="$picture, $label"
      results+=("trial $trial | $label | rating $rating | $(grep -v '^===' <<< "$output" | grep . | tr '\n' ' ')")
    done
  done
done
