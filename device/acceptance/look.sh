#!/usr/bin/env bash
# The first look: shows five test patterns one after the other, asks about each what only an eye can tell, and
# reads the panel's own numbers meanwhile. Takes about three minutes. Puts back what was showing.
#   ./look.sh
# No sudo needed. Over SSH, together with the survey: see README.md, stage 1.
set -uo pipefail

ACCEPTANCE_DIRECTORY="$(dirname "${BASH_SOURCE[0]}")"
# shellcheck source=device/acceptance/lib.sh
source "$ACCEPTANCE_DIRECTORY/lib.sh"

SECONDS_EACH="${SECONDS_EACH:-15}"
# The picture and its brightness, and what is right about it
LOOKS=(
  "bars:60|From the left: white, yellow, light blue, green, pink, red, blue, black. Each bar runs from top to bottom"
  "grey:60|An even grey that stands still, also when you look past it and when you move your eyes quickly"
  "white:100|All white: no pixel sparkles, none is dark or coloured, no row is brighter than its neighbours"
  "gradient:5|Dark at the left, a little lighter at the right, in even steps; nothing twinkles"
  "scroll:60|The line of text glides: no jerk, no double edge, no faint copy of it in the rows above or below"
)

if ! remember_picture; then
  echo "look.sh: the app does not answer on this Pi: see README.md, stage 0, \"Dark, but SSH answers\"" >&2
  exit 1
fi
trap 'exit 1' INT TERM HUP
trap restore_picture EXIT

read_line "$SOC_TEMPERATURE_FILE"
verdict note "temperature at the start: $((${LINE:-0} / 1000)) C"
for look in "${LOOKS[@]}"; do
  picture="${look%%|*}"
  echo
  echo "=== $picture"
  echo "right is: ${look#*|}"
  show_picture "$picture" || { verdict BAD "$picture: the app did not show it"; continue; }
  # The first second still holds the picture before
  sleep 1
  numbers="$("$ACCEPTANCE_DIRECTORY/loads.sh" quiet "$SECONDS_EACH" 2>&1 | grep -E '^(panel|cost):')"
  echo "$numbers"
  answer=""
  until [[ "$answer" =~ ^[yn] ]]; do
    echo -n "Is it right? y, or n and what is wrong: "
    read -r answer || { answer="not answered"; break; }
  done
  verdict_if "$picture looks right" "$answer" test "${answer:0:1}" = y
  if [[ "$numbers" =~ longest_repeat_run=([0-9]+) ]]; then
    verdict_if "$picture ran smoothly" "at most ${BASH_REMATCH[1]} frames in a row repeated" test "${BASH_REMATCH[1]}" -lt 3
  fi
  if [[ "$numbers" =~ refresh_thread=([0-9]+) ]]; then
    refresh_share="${BASH_REMATCH[1]}"
  fi
done

read_line "$SOC_TEMPERATURE_FILE"
verdict_if "cool enough to go on (under 70 C, where the app begins to dim)" "$((${LINE:-0} / 1000)) C" test "${LINE:-0}" -lt 70000
verdict_if "the thread that refreshes the LEDs rests between refreshes (about 65% of its core expected, under 90%)" \
  "${refresh_share:-unknown}%" test "${refresh_share:-100}" -lt 90
print_verdicts
