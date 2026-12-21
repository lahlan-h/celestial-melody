#!/usr/bin/env bash
# Counts which core the SD card's interrupt thread (irq/NN-mmc0) last ran on, sampled as fast as the shell
# can read it, for a number of seconds. It reads only /proc with the shell's own commands, so it keeps
# working if the SD card stops answering. It changes nothing and needs no sudo.
set -uo pipefail

SECONDS_TO_WATCH="${1:-20}"

thread_id="$(pgrep -f 'irq/[0-9]+-mmc0')"
stat_file="/proc/$thread_id/stat"
samples_on_core=(0 0 0 0)
first_seen_on_core_3=""
turns_at_start="$(cut -d' ' -f3 "/proc/$thread_id/schedstat")"

SECONDS=0
while ((SECONDS < SECONDS_TO_WATCH)); do
  read -r -a fields < "$stat_file"
  core=${fields[38]}
  samples_on_core[core]=$((samples_on_core[core] + 1))
  if [[ "$core" == 3 && -z "$first_seen_on_core_3" ]]; then
    first_seen_on_core_3="$SECONDS s in"
    echo "SD interrupt thread seen on core 3, $first_seen_on_core_3"
  fi
done

turns=$(($(cut -d' ' -f3 "/proc/$thread_id/schedstat") - turns_at_start))
echo "SD interrupt thread ran $turns times in $SECONDS_TO_WATCH s; samples by core it last ran on:" \
  "core0 ${samples_on_core[0]}, core1 ${samples_on_core[1]}, core2 ${samples_on_core[2]}, core3 ${samples_on_core[3]}"
grep mmc0 /proc/interrupts
