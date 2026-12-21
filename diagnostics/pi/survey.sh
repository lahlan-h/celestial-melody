#!/usr/bin/env bash
# Prints how the Pi is set up and what the running display is doing. It changes nothing and needs no sudo.
#   ssh pi@celestial.local 'bash -s' < diagnostics/pi/survey.sh
set -uo pipefail

section() {
  echo
  echo "=== $1"
}

survey() {
  section "The Pi"
  tr -d '\0' < /proc/device-tree/model; echo
  uname -a
  grep -E "^(PRETTY_NAME|VERSION_CODENAME)" /etc/os-release
  date
  uptime

  section "Power and heat"
  vcgencmd get_throttled
  vcgencmd measure_temp
  vcgencmd measure_volts core
  vcgencmd get_config arm_freq
  vcgencmd get_config temp_soft_limit
  vcgencmd get_config temp_limit
  for cpu in 0 1 2 3; do
    echo "cpu$cpu $(cat /sys/devices/system/cpu/cpu$cpu/cpufreq/scaling_governor) $(cat /sys/devices/system/cpu/cpu$cpu/cpufreq/scaling_cur_freq) kHz"
  done
  free -m
  /usr/sbin/swapon --show
  cat /proc/loadavg

  section "How the Pi was booted"
  cat /proc/cmdline
  echo "isolated cores: $(cat /sys/devices/system/cpu/isolated)"
  grep -v -e '^#' -e '^$' /boot/firmware/config.txt
  echo "sound module: $(lsmod | grep -c '^snd_bcm2835') loaded"
  echo "realtime budget: $(cat /proc/sys/kernel/sched_rt_runtime_us) of $(cat /proc/sys/kernel/sched_rt_period_us) us"

  section "Why and when the Pi last restarted"
  journalctl --list-boots --no-pager 2>&1 | tail -6
  journalctl -b -1 --no-pager -n 12 2>&1 | cut -c1-200
  journalctl -b --no-pager 2>&1 | grep -i -E "under-?voltage|oom|out of memory|thermal|throttl" | tail -10

  section "Docker"
  docker --version
  docker ps -a --format '{{.Names}}  {{.Image}}  {{.Status}}'
  docker images --format '{{.Repository}}:{{.Tag}}  {{.ID}}  {{.CreatedAt}}  {{.Size}}'
  cd ~/celestial-melody || return 1
  local container
  container="$(docker compose ps -q celestial-melody)"
  docker inspect -f 'started={{.State.StartedAt}} restarts={{.RestartCount}} image={{.Image}}' "$container"
  docker compose exec -T celestial-melody node -p '"app " + require("/app/package.json").version + ", node " + process.version'
  ls -la ~/celestial-melody

  section "What the matrix driver said as the display started (the display's last 400 log lines, filtered)"
  docker logs --tail 400 "$container" 2>&1 \
    | grep -i -E "realtime|priority|isolcpus|suggestion|snd_bcm|flicker|need root|error|warn" | cut -c1-200 | tail -20

  section "The display's threads: scheduling class (FF is realtime), realtime priority, core, CPU"
  local display_process_id
  display_process_id="$(pgrep -o -f '^node .* src/index.ts$')"
  ps -L -o tid,cls,rtprio,psr,pcpu,comm -p "$display_process_id"
  for task in /proc/"$display_process_id"/task/*; do
    echo "$(basename "$task") may run on cores $(grep Cpus_allowed_list "$task"/status | cut -f2)"
  done | sort | uniq -c -f1 | head -20

  section "Everything that ran on core 3, the core kept for the panel"
  ps -eLo psr,cls,rtprio,pcpu,tid,comm | awk 'NR == 1 || $1 == 3'

  section "Interrupts handled by each core over 10 seconds (only those that changed)"
  cat /proc/interrupts > /tmp/celestial-interrupts-before
  top -H -b -n 2 -d 10 -w 160 -o %CPU | awk '/^top -/ { sample++ } sample == 2' | head -24
  cat /proc/interrupts | diff /tmp/celestial-interrupts-before - | grep '^>' | cut -c1-150
  rm /tmp/celestial-interrupts-before

  section "Network"
  /usr/sbin/iw dev wlan0 get power_save
  /usr/sbin/iw dev wlan0 link | grep -E "signal|bitrate"

  section "Heat again, after a minute of looking"
  vcgencmd measure_temp
  vcgencmd get_throttled
}

survey < /dev/null
