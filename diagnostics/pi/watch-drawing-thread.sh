#!/usr/bin/env bash
# Watches the running display's drawing thread from outside, ten times a second, and prints every moment
# it was not ticking over as usual: busy for a whole tenth of a second (drawing takes under a hundredth),
# or waiting on the SD card or swap. It changes nothing and needs no sudo.
#   ssh pi@celestial.local celestial-melody-diagnostics/watch-drawing-thread.sh [seconds]
set -uo pipefail

SECONDS_TO_WATCH="${1:-120}"
BUSY_TICKS=6

display_process_id="$(pgrep -o -f '^node .* src/index.ts$')"
# The drawing thread is the display's busiest after the panel's own refresh thread, which is realtime
drawing_thread_id="$(ps -L -o tid,cls,pcpu -p "$display_process_id" | awk '$2 == "TS"' | sort -k3 -n -r | head -1 | awk '{ print $1 }')"
stat_file="/proc/$display_process_id/task/$drawing_thread_id/stat"
echo "display process $display_process_id, drawing thread $drawing_thread_id, uptime of display: $(ps -o etime= -p "$display_process_id")"
ps -L -o tid,cls,pcpu,comm -p "$display_process_id" | sort -k3 -n -r | head -4

read -r -a fields < "$stat_file"
last_ticks=$((fields[13] + fields[14]))
last_faults=${fields[11]}
first_ticks=$last_ticks
first_faults=$last_faults
unusual_samples=0
started_at=$(date +%s%N)

for ((sample = 0; sample < SECONDS_TO_WATCH * 10; sample++)); do
  sleep 0.1
  read -r -a fields < "$stat_file"
  ticks=$((fields[13] + fields[14]))
  faults=${fields[11]}
  state=${fields[2]}

  if ((ticks - last_ticks >= BUSY_TICKS || faults > last_faults)) || [[ "$state" == "D" ]]; then
    unusual_samples=$((unusual_samples + 1))
    elapsed_ms=$((($(date +%s%N) - started_at) / 1000000))
    echo "at $((elapsed_ms / 1000)).$(printf '%03d' $((elapsed_ms % 1000)))s: busy $((ticks - last_ticks))0 ms of the last ~100, $((faults - last_faults)) reads from disk or swap, state $state"
  fi

  last_ticks=$ticks
  last_faults=$faults
done

elapsed_ms=$((($(date +%s%N) - started_at) / 1000000))
echo "watched $((elapsed_ms / 1000)) s: $unusual_samples unusual samples, thread used $(((last_ticks - first_ticks) * 1000 / (elapsed_ms / 10)))% of a core x10, $((last_faults - first_faults)) reads from disk or swap"
free -m | sed -n 2,3p
