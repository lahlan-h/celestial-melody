#!/usr/bin/env bash
# Prints where a running display's time and memory go. It changes nothing on the Pi and needs no sudo.
# Run it from the Mac while a song is playing, so the record is spinning:
#   ssh pi@celestial.local 'bash -s' < pi/measure.sh
set -uo pipefail

MEASURE_SECONDS=10

section() {
  echo
  echo "=== $1"
}

# The script arrives on standard input, which a command that reads its input would otherwise swallow the
# rest of. Bash reads a whole function before running it, and the function is run with no input
measure() {
  section "Power, heat and memory"
  vcgencmd get_throttled
  vcgencmd measure_temp
  free -m
  /usr/sbin/swapon --show
  cat /proc/loadavg

  section "How the Pi was booted"
  cat /proc/cmdline
  grep -v -e '^#' -e '^$' /boot/firmware/config.txt

  section "Boot time"
  systemd-analyze
  systemd-analyze blame --no-pager | head -15
  systemd-analyze critical-chain docker.service --no-pager

  section "When each part of startup happened, in seconds since power on"
  local startup_events="celestial-melody-boot|Started docker|Reached target (network|multi-user)"
  startup_events="$startup_events|wlan0.*(activated|connected)|Startup finished|Initial clock synchronization"
  journalctl -b -o short-monotonic --no-pager | grep -i -E "$startup_events" | head -25
  echo "booted: $(uptime -s)"
  docker inspect -f '{{.Name}} started={{.State.StartedAt}} restarts={{.RestartCount}}' $(docker ps -q)

  section "What is running in the background"
  systemctl list-units --type=service --state=running --no-pager --no-legend
  systemctl is-enabled bluetooth ModemManager avahi-daemon triggerhappy cloud-init 2>&1 | paste -sd' '
  /usr/sbin/iw dev wlan0 get power_save
  /usr/sbin/iw dev wlan0 link | grep -E "signal|bitrate"

  section "CPU and memory by process, averaged over $MEASURE_SECONDS seconds"
  top -b -n 2 -d "$MEASURE_SECONDS" -o %CPU -w 160 | awk '/^top -/ { sample++ } sample == 2' | head -22
  docker stats --no-stream

  section "The display's own threads, averaged over $MEASURE_SECONDS seconds, then by CPU core (PSR)"
  # Anchored to the start of the command line, so it matches Node itself and not Docker's init that
  # started it
  local display_process_id
  display_process_id="$(pgrep -o -f '^node .* src/index.ts$')"
  top -H -b -n 2 -d "$MEASURE_SECONDS" -p "$display_process_id" -w 160 -o %CPU 2>/dev/null \
    | awk '/^top -/ { sample++ } sample == 2' | head -16
  ps -L -o tid,psr,pcpu,comm -p "$display_process_id" | sort -k3 -n -r | head -8

  cd ~/celestial-melody || return 1

  section "How long the display takes to answer its own page, in seconds"
  local port
  port="$(grep '^PORT=' .env | cut -d= -f2)"
  for attempt in 1 2 3 4 5; do
    curl -s -o /dev/null -w '/api/status %{time_total}\n' "http://localhost:$port/api/status"
  done

  section "How long each frame takes to draw on this Pi, without touching the panel"
  # Started the way the Dockerfile starts the display, so the frames are compiled the way its frames are
  docker compose exec -T celestial-melody node --no-turbofan --import tsx --input-type=module -e '
    const display = await import("@celestial-melody/display");
    const albumArt = display.createFrame().fill(0x66);
    const FRAMES = 300;
    const FRAME_MS = 1000 / 30;

    const time = (name, drawFrame) => {
      for (let frame = 0; frame < 30; frame++) drawFrame(frame);
      const startedAt = performance.now();
      for (let frame = 0; frame < FRAMES; frame++) drawFrame(frame);
      console.log(name.padEnd(20), ((performance.now() - startedAt) / FRAMES).toFixed(2), "ms a frame");
    };

    const { startup, resting } = display.animations;
    time("record", (frame) => display.drawRecord(albumArt, frame / 30));
    time("startup animation", (frame) => startup.drawFrame((frame * display.STARTUP_ANIMATION_MS) / FRAMES));
    time("resting animation", (frame) => resting.drawFrame(frame * FRAME_MS));
    time("status indicator", (frame) => display.drawStatusIndicator(albumArt, "updating", frame * FRAME_MS));
    console.log("node", process.version, "memory", Math.round(process.memoryUsage.rss() / 1e6), "MB");
  '
}

measure < /dev/null
