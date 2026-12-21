#!/usr/bin/env bash
# Runs a group of panel tests on the Pi. The display is stopped while they run, as only one program can
# drive the panel, and started again however this ends. Needs no sudo. The kit (this file, hwtest, the
# frames) is copied to the Pi by diagnostics/pi/send-kit.sh.
#   ssh pi@celestial.local celestial-melody-diagnostics/panel-tests.sh <group>
set -uo pipefail

KIT="$(cd "$(dirname "$0")" && pwd)"
DISPLAY_DIRECTORY=~/celestial-melody
# The product's settings for the panel up to v0.2.2, which every result in results/ was measured against.
# It has used the STEADY settings below since
PRODUCT="--led-pwm-dither-bits=2 --led-limit-refresh=200"

cd "$DISPLAY_DIRECTORY" || exit 1
DISPLAY_CONTAINER="$(docker compose ps -a -q celestial-melody)"
DISPLAY_IMAGE="$(docker inspect -f '{{.Image}}' "$DISPLAY_CONTAINER")"

start_display() {
  docker compose start celestial-melody > /dev/null 2>&1
  echo
  echo "display started again: $(docker inspect -f '{{.State.Status}}' "$DISPLAY_CONTAINER")"
}

stop_display() {
  trap start_display EXIT
  docker compose stop celestial-melody > /dev/null 2>&1
}

# The matrix library alone, in a container only so that it runs as root without sudo
hardware_test() {
  docker run --rm --privileged -v "$KIT":/kit:ro --entrypoint /kit/hwtest "$DISPLAY_IMAGE" \
    "$@" --font=/kit/10x20.bdf 2>&1
}

# Node and the binding, in the released image
node_test() {
  docker run --rm --privileged -v "$KIT":/kit:ro -w /app/packages/core --entrypoint node "$DISPLAY_IMAGE" \
    --import tsx /kit/node-panel-test.mts "$@" 2>&1
}

heat() {
  echo "[$(date +%T)] $(vcgencmd measure_temp) $(vcgencmd get_throttled)"
}

# How fast the panel refreshes at each setting when nothing holds it back, and how even that is. Nothing
# to watch: the panel shows plain grey
group_rates() {
  for pwm_bits in 11 10 9 8; do
    for dither_bits in 0 2; do
      hardware_test field --seconds=4 --led-pwm-bits=$pwm_bits --led-pwm-dither-bits=$dither_bits
    done
  done
  hardware_test field --seconds=20 $PRODUCT
}

# Still pictures at five panel settings, to judge flicker with nothing moving. The top half is mid grey and
# the bottom half is blocks of the dimmest greys and ambers. Each shows its label first
group_flicker() {
  hardware_test flicker --seconds=9 --label=F1 $PRODUCT
  hardware_test flicker --seconds=9 --label=F2
  hardware_test flicker --seconds=9 --label=F3 --led-pwm-dither-bits=1
  hardware_test flicker --seconds=9 --label=F4 --led-pwm-dither-bits=2
  hardware_test flicker --seconds=9 --label=F5 --led-pwm-lsb-nanoseconds=65
}

# Moving pictures, all at the product's panel settings, to judge how smoothly things move. M1 to M3 and M6
# have none of celestial-melody's code running; M4 and M5 go through Node and the binding
group_motion() {
  local product_drawing=/kit/record-product-drawing.rgb
  local reference_drawing=/kit/record-reference-drawing.rgb

  hardware_test bar --seconds=12 --label=M1 $PRODUCT
  hardware_test play --seconds=12 --label=M2 --frames=$product_drawing $PRODUCT
  hardware_test play --seconds=12 --label=M3 --frames=$reference_drawing $PRODUCT
  hardware_test label --label=M4
  node_test product --seconds=12 --label=M4
  node_test play --seconds=12 --label=M5 --frames=$reference_drawing
  hardware_test play --seconds=12 --label=M6 --frames=$reference_drawing --refreshes-per-frame=6 --frame-step=6 $PRODUCT
}

# The product's render loop and the refresh-paced loop through Node, for long enough to tell a slow start
# from stalls that keep coming, with swap activity beside them
group_node_stalls() {
  vmstat 5 14 &
  node_test product --seconds=45 --label=N1
  node_test play --seconds=20 --label=N2 --frames=/kit/record-reference-drawing.rgb
  wait
}

# Every watched test in one go, for filling in a sheet as the labels come up. F1 to F5 and M1 to M6 are as
# in the groups above. F6 and F7 hold a steadier setting to a fixed rate, and F8 is F1 again with a program
# starting other programs once a second beside it, to see whether the rest of the Pi being busy shows
group_watched() {
  group_flicker
  hardware_test flicker --seconds=9 --label=F6 --led-pwm-dither-bits=1 --led-limit-refresh=150
  hardware_test flicker --seconds=9 --label=F7 --led-pwm-lsb-nanoseconds=65 --led-limit-refresh=150

  "$KIT"/watch.sh > /dev/null 2>&1 &
  local busy_program=$!
  hardware_test flicker --seconds=9 --label=F8 $PRODUCT
  kill $busy_program

  group_motion
}

# A setting the watched tests found steady (F7), at which the refresh thread sleeps for part of every
# refresh. Anything else that lands on core 3 gets a turn, so this setting can't starve the SD card
STEADY="--led-pwm-lsb-nanoseconds=65 --led-limit-refresh=150"

# Reads the SD card hard, past the Pi's cache, until stopped
read_sd_card() {
  while true; do
    dd if="$KIT"/record-product-drawing.rgb of=/dev/null bs=64k iflag=direct 2> /dev/null
  done
}

# Where the SD card's interrupt thread runs while the panel is being refreshed and the card is busy. If it
# is ever seen on core 3, the core the refresh thread holds, then at a setting where that thread never
# sleeps the SD card could be left waiting for good
group_sd_thread() {
  read_sd_card &
  local sd_reader=$!

  echo "=== SD card busy, panel idle"
  "$KIT"/watch-sd-interrupt-thread.sh 10
  echo "=== SD card busy, panel refreshing at the steady setting, measuring thread realtime as in every test so far"
  "$KIT"/watch-sd-interrupt-thread.sh 26 &
  hardware_test field --seconds=22 $STEADY
  wait %2
  echo "=== SD card busy, panel refreshing at the steady setting, no other realtime thread, as in the product"
  "$KIT"/watch-sd-interrupt-thread.sh 26 &
  hardware_test field --seconds=22 --plain-priority=1 $STEADY
  wait %2

  kill $sd_reader
}

# The moving pictures again at the steady setting. At 150 refreshes a second a frame every refresh turns the
# record 7.5 times a minute. M4 is the product's own loop, so it runs at the product's own setting
group_motion_steady() {
  local product_drawing=/kit/record-product-drawing.rgb
  local reference_drawing=/kit/record-reference-drawing.rgb

  hardware_test bar --seconds=12 --label=M1 $STEADY
  hardware_test play --seconds=12 --label=M2 --frames=$product_drawing $STEADY
  hardware_test play --seconds=12 --label=M3 --frames=$reference_drawing $STEADY
  hardware_test label --label=M4 $STEADY
  node_test product --seconds=12 --label=M4
  node_test play --seconds=12 --label=M5 --frames=$reference_drawing --dither-bits=0 --lsb-nanoseconds=65 --limit-refresh=150
  hardware_test play --seconds=12 --label=M6 --frames=$reference_drawing --refreshes-per-frame=5 --frame-step=5 $STEADY
}

# Whether the product's render loop freezes less when the panel's refresh thread is not busy all the time.
# The loop, the scene and the frame rate are the product's in every run; only the panel setting changes,
# and the two settings take turns so that a change in the Pi's memory over the minutes can't pass for one
group_stall_settings() {
  for turn in 1 2; do
    heat
    node_test product --seconds=90 --label="product setting, turn $turn"
    heat
    node_test product --seconds=90 --label="steady setting, turn $turn" --panel=steady
  done
}

milliseconds_to() {
  local started_at=$(date +%s%N)
  "$@" > /dev/null 2>&1
  echo $((($(date +%s%N) - started_at) / 1000000))
}

# For PROBE_SECONDS, how long an ordinary program takes to get a turn on core 3, and how long a small read
# from the SD card takes, each timed over and over
probe_core_3_and_sd_card() {
  local probe_seconds=$1 started_at=$SECONDS
  (while ((SECONDS - started_at < probe_seconds)); do
    echo "  $(date +%T.%N | cut -c1-12) a turn on core 3 took $(milliseconds_to taskset -c 3 true) ms"
  done) &
  (while ((SECONDS - started_at < probe_seconds)); do
    echo "  $(date +%T.%N | cut -c1-12) reading 64 kB from the SD card took $(milliseconds_to dd if="$KIT"/record-product-drawing.rgb of=/dev/null bs=64k count=1 skip=$((RANDOM % 200)) iflag=direct) ms"
    sleep 0.2
  done) &
  wait
}

core_3_workers() {
  for thread in $(ps -eLo psr,tid,comm | awk '$1 == 3 && $3 ~ /kworker|ksoftirqd/ { print $2 }'); do
    echo "$(cat /proc/$thread/comm) $(cat /proc/$thread/schedstat)"
  done | awk '{ printf "  %-28s ran %8.1f ms, waited %9.1f ms, %6d turns\n", $1, $2 / 1e6, $3 / 1e6, $4 }'
}

# What happens to everything else on core 3 while a thread like the refresh thread holds it without a
# break. The hog is busy for 6 seconds and then goes by itself, well inside the 10 seconds the SD card
# driver waits before it gives up, so nothing is left waiting long enough to fail
group_core_3_hog() {
  echo "=== nothing holding core 3"
  probe_core_3_and_sd_card 3 | sort
  echo "=== kernel workers on core 3 before"
  core_3_workers

  local hog_output
  hog_output="$(mktemp)"
  hardware_test hog --seconds=6 > "$hog_output" &
  while ! grep -q "hog started" "$hog_output"; do sleep 0.1; done
  echo "=== $(date +%T.%N | cut -c1-12) a realtime thread now holds core 3 for 6 s without a break"
  probe_core_3_and_sd_card 8 | sort
  wait
  cat "$hog_output"
  rm "$hog_output"
  echo "=== kernel workers on core 3 after"
  core_3_workers
}

GROUP="${1:?Name a group of tests}"
heat
stop_display
"group_$GROUP"
heat
