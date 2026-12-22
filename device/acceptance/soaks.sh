#!/usr/bin/env bash
# Stage 5 in one go: the four runs of soak.sh one after the other, about 33 hours, with one sudo password at the
# start and none after it.
#   sudo ./soaks.sh
# Ctrl-C ends the run it is in, verdicts included, and goes on with the next. To end them all, close the connection.
set -uo pipefail

ACCEPTANCE_DIRECTORY="$(dirname "${BASH_SOURCE[0]}")"

# The name README.md gives it, and what soak.sh is told
RUNS=(
  "heat, the usual pictures|240 --show=clock:60 --until-settled"
  "heat, the brightest picture|240 --show=white:100 --until-settled"
  "an idle hour|60 --show=clock:60"
  "the day|1440"
)

if [[ $# -ne 0 ]]; then
  sed -n '2,5s/^# \{0,1\}//p' "${BASH_SOURCE[0]}" >&2
  exit 2
fi
[[ "$(id -u)" == 0 ]] || { echo "soaks.sh: run this with sudo" >&2; exit 1; }
# Caught and not ignored: what is ignored here would be ignored by soak.sh too
trap : INT

for index in "${!RUNS[@]}"; do
  run="${RUNS[index]}"
  echo
  echo "=== RUN $((index + 1)) of ${#RUNS[@]}: ${run%%|*}"
  read -r -a options <<< "${run#*|}"
  "$ACCEPTANCE_DIRECTORY/soak.sh" "${options[@]}"
done
echo
echo "=== ALL RUNS DONE"
