#!/usr/bin/env bash
# Prints how the Pi is set up and what it is doing, for pasting back. It changes nothing.
#   sudo ./survey.sh
# Over SSH, with the output kept on the laptop:
#   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/survey.sh | tee survey.txt
# Without sudo it still runs; the parts that need root say so.
#
# It answers the questions that only the Pi can settle: whether the kernel can run the panel's core
# without timer ticks, which core handles which interrupt, how much memory the firmware and the kernel
# keep back, what the SD card is, whether the supply sagged, and whether the last reset left a message.
set -uo pipefail

section() {
  echo
  echo "=== $1"
}

# Runs a command and shows what it was, so that a missing tool reads as that and not as an empty answer.
show() {
  echo "\$ $*"
  "$@" 2>&1 || echo "(failed or not available: $1)"
}

show_file() {
  if [[ -r "$1" ]]; then
    echo "$1: $(tr -d '\0' < "$1")"
  else
    echo "$1: (cannot be read)"
  fi
}

section "The Pi"
show_file /proc/device-tree/model
grep -E '^(Revision|Model)' /proc/cpuinfo
show uname -a
grep -E '^(PRETTY_NAME|VERSION_CODENAME)=' /etc/os-release
show dpkg --print-architecture
show date
show uptime
show vcgencmd version

section "How it was booted"
show cat /proc/cmdline
show_file /sys/devices/system/cpu/isolated
show_file /sys/devices/system/cpu/nohz_full
echo "cgroup controllers (a memory limit in a unit only works if memory is among them):"
show_file /sys/fs/cgroup/cgroup.controllers
echo "/boot/firmware/config.txt without comments and blank lines:"
grep -v -e '^[[:space:]]*#' -e '^[[:space:]]*$' /boot/firmware/config.txt 2>&1 | sed 's/^/  /'
show vcgencmd get_config int
show findmnt --noheadings --output TARGET,SOURCE,FSTYPE,OPTIONS /
show findmnt --noheadings --output TARGET,SOURCE,FSTYPE,OPTIONS /boot/firmware
show findmnt --noheadings --output TARGET,SOURCE,FSTYPE,OPTIONS /data
echo "sound module loaded: $(grep -c '^snd_bcm2835 ' /proc/modules) (0 is right)"

section "Kernel configuration: can the panel's core run without timer ticks and RCU callbacks?"
kernel_config="/boot/config-$(uname -r)"
if [[ -r "$kernel_config" ]]; then
  grep -E '^(# )?CONFIG_(NO_HZ|NO_HZ_IDLE|NO_HZ_FULL|RCU_NOCB_CPU|CPU_ISOLATION|PREEMPT|PREEMPT_RT|PREEMPT_DYNAMIC|HZ|HZ_[0-9]+|IRQ_FORCED_THREADING|IRQ_TIME_ACCOUNTING|WQ_POWER_EFFICIENT_DEFAULT|PSTORE|PSTORE_RAM|PSTORE_CONSOLE|BLK_DEV_LOOP|CPU_FREQ_DEFAULT_GOV_[A-Z]+)[= ]' \
    "$kernel_config"
else
  echo "$kernel_config is not there. To read the configuration from the running kernel instead:"
  echo "  sudo modprobe configs && zcat /proc/config.gz | grep -E 'NO_HZ|RCU_NOCB|CPU_ISOLATION'"
fi

section "Memory, the graphics reserve and swap"
show free -m
grep -E '^(MemTotal|MemAvailable|CmaTotal|CmaFree|SwapTotal|SwapFree|Mlocked):' /proc/meminfo
show vcgencmd get_mem arm
show vcgencmd get_mem gpu
show swapon --show
show zramctl
grep -E '^(pswpin|pswpout|pgmajfault) ' /proc/vmstat

section "Processor: governor, speed, temperature"
for cpu in /sys/devices/system/cpu/cpu[0-9]*; do
  echo "$(basename "$cpu"): governor $(cat "$cpu/cpufreq/scaling_governor" 2> /dev/null || echo unknown)," \
    "$(cat "$cpu/cpufreq/scaling_cur_freq" 2> /dev/null || echo unknown) kHz"
done
show_file /sys/class/thermal/thermal_zone0/temp
show_file /proc/loadavg
show_file /proc/sys/kernel/sched_rt_runtime_us

section "Supply and throttling (bit 0 or 16 set: the 5 V supply sagged; 0x0 may only mean no detector, so measure)"
show_file /sys/devices/platform/soc/soc:firmware/get_throttled
show vcgencmd get_throttled
show vcgencmd measure_volts core
echo "reset cause, as the firmware reports it:"
show vcgencmd get_rsts

section "Interrupts per core (the last column of numbers is core 3, the panel's)"
show cat /proc/interrupts
echo
echo "Only the lines that changed over 10 seconds:"
before="$(cat /proc/interrupts)"
sleep 10
diff <(echo "$before") /proc/interrupts | grep '^>' | cut -c 1-150
echo
show cat /proc/softirqs

section "Everything that is on core 3 right now"
ps -eLo psr,cls,rtprio,pcpu,tid,comm | awk 'NR == 1 || $1 == 3'

section "The panel's and the app's threads (FF is realtime; the app's Cpus_allowed_list must be 0-2)"
for program in panel app updater; do
  process="$(pgrep -o -x "$program" || true)"
  if [[ -n "$process" ]]; then
    ps -L -o pid,tid,cls,rtprio,psr,pcpu,rss,comm -p "$process"
    grep -E '^(VmRSS|VmLck|Threads|Cpus_allowed_list)' "/proc/$process/status"
  else
    echo "$program is not running"
  fi
done

section "GPIO 18 and GPIO 4 (the Bonnet's PWM mod joins them; alt5 on 18 while the panel runs)"
show pinctrl get 18
show pinctrl get 4

section "SD card"
for attribute in name type manfid oemid date hwrev fwrev preferred_erase_size; do
  show_file "/sys/block/mmcblk0/device/$attribute"
done
show_file /sys/block/mmcblk0/size
show_file /sys/block/mmcblk0/queue/scheduler
show_file /sys/kernel/debug/mmc0/ios
show df -h / /boot/firmware /data
grep -E ' (mmcblk0|loop[0-9]+) ' /proc/diskstats

section "Hardware watchdog and journal"
show systemctl show --property=RuntimeWatchdogUSec,RebootWatchdogUSec
for attribute in identity state timeout timeleft; do
  show_file "/sys/class/watchdog/watchdog0/$attribute"
done
show journalctl --disk-usage

section "What the last reset left behind (pstore; needs sudo)"
show ls -la /sys/fs/pstore
show ls -laR /var/lib/systemd/pstore
while IFS= read -r -d '' record; do
  echo "--- the last 60 lines of $record"
  tail -n 60 "$record"
done < <(find /sys/fs/pstore /var/lib/systemd/pstore -type f -print0 2> /dev/null)
echo "ramoops in the device tree: $(compgen -G '/proc/device-tree/reserved-memory/ramoops*' || echo none)"

section "Trouble in this boot's kernel log"
journalctl --dmesg --no-pager --output=short-precise 2>&1 |
  grep -i -E 'under-?voltage|oom|out of memory|thermal|throttl|mmc[0-9]|I/O error|EXT4-fs (error|warning)|watchdog|ramoops|pstore' |
  tail -n 40

section "Services running"
show systemctl list-units --type=service --state=running --no-pager --no-legend

section "Timers (every line here is something that runs by itself; see device/README.md for the list)"
show systemctl list-timers --all --no-pager
echo
echo "Masked or disabled by provisioning:"
show systemctl list-unit-files --no-pager --no-legend --state=masked

section "Units that failed"
show systemctl list-units --failed --no-pager --no-legend

section "celestial"
show systemctl list-units 'celestial-*' 'data.mount' --all --no-pager --no-legend
show cat /run/celestial/select.json
show /usr/local/lib/celestial/selector status
show cat /usr/local/lib/celestial/factory/VERSION
show ls -la /data /data/releases /data/state
show systemctl show celestial-panel.service celestial-app.service celestial-updater.service \
  --property=Id,NRestarts,ExecMainStartTimestamp,MemoryCurrent

section "Wi-Fi"
show iw dev wlan0 get power_save
iw dev wlan0 link 2>&1 | grep -E 'signal|bitrate' || echo "(no link information)"
# Counts only: the file names hold the network's name
for directory in /etc/netplan /etc/NetworkManager/system-connections /run/NetworkManager/system-connections; do
  echo "$directory: $(find "$directory" -maxdepth 1 -type f 2> /dev/null | wc -l) files"
done

section "Heat again, after the time this took"
show_file /sys/class/thermal/thermal_zone0/temp
show vcgencmd get_throttled
