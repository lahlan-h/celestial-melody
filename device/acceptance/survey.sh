#!/usr/bin/env bash
# Prints how the Pi is set up and what it is doing, for pasting back, and at the end its verdicts on what
# can be judged without an eye on the panel. Takes about a minute and changes nothing.
#   sudo ./survey.sh
# Over SSH, with the output kept on the laptop:
#   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/survey.sh | tee survey.txt
# Without sudo it still runs; the parts that need root say so.
#
# It answers the questions that only the Pi can settle: whether the kernel can run the panel's core
# without timer ticks, which core handles which interrupt, how much memory the firmware and the kernel
# keep back, what the SD card is, whether the supply sagged, and whether the last reset left a message.
set -uo pipefail

ACCEPTANCE_DIRECTORY="$(dirname "${BASH_SOURCE[0]}")"
# shellcheck source=device/acceptance/lib.sh
source "$ACCEPTANCE_DIRECTORY/lib.sh"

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

section "How long the start took (from the kernel's start; the firmware before it is not counted)"
show systemd-analyze time
show systemd-analyze critical-chain --no-pager celestial-panel.service celestial-app.service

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

section "Ten seconds of the picture, and what each program took of a core"
ten_seconds="$("$ACCEPTANCE_DIRECTORY/loads.sh" quiet 10 2>&1)"
echo "$ten_seconds"

section "The panel's and the app's threads (FF is realtime; the app's Cpus_allowed_list must be 0-2)"
for program in panel app updater; do
  process="$(pgrep -o -x "$program" || true)"
  if [[ -n "$process" ]]; then
    ps -L -o pid,tid,cls,rtprio,psr,pcpu,rss,comm -p "$process"
    grep -E '^(VmRSS|VmHWM|VmLck|VmSwap|Threads|Cpus_allowed_list)' "/proc/$process/status"
  else
    echo "$program is not running"
  fi
done

section "What the panel program said when it started"
journalctl --boot --unit=celestial-panel.service --no-pager --output=short-monotonic 2>&1 | head -n 40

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
# /var/log/journal is there on a stock system, and the first start may have left files in it. What counts is whether
# the journal service has any of them open now
journals_on_card="$(find "/proc/$(pgrep -o -x systemd-journal)/fd" -lname '/var/log/journal/*' 2> /dev/null | wc -l)"
echo "journals kept on the card: $journals_on_card (needs sudo)"

section "What writes to the card by itself (soak.sh measures how much)"
show stat -c '%y %n' /var/lib/systemd/timesync/clock
show systemd-analyze cat-config --no-pager systemd/timesyncd.conf
show systemctl is-enabled rpi-zram-writeback.timer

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

section "The app's private files (not what is in them)"
show stat -c '%a %U %n' /data/app /data/app/hotspot-password
echo "network-config on the boot partition: $(grep -Eqi 'password|psk' /boot/firmware/network-config 2> /dev/null &&
  echo "HOLDS A WI-FI PASSWORD, see README.md, stage 6" || echo "no password in it, or not there")"

section "Wi-Fi"
show iw dev wlan0 get power_save
iw dev wlan0 link 2>&1 | grep -E 'signal|bitrate' || echo "(no link information)"
# Counts only: the file names hold the network's name
for directory in /etc/netplan /etc/NetworkManager/system-connections /run/NetworkManager/system-connections; do
  echo "$directory: $(find "$directory" -maxdepth 1 -type f 2> /dev/null | wc -l) files"
done

echo "addresses the internet could reach by IPv6: $(ip -6 -oneline address show scope global 2> /dev/null | grep -vc ' f[cd]')"

section "Heat again, after the time this took"
show_file /sys/class/thermal/thermal_zone0/temp
show vcgencmd get_throttled

# What was found, set beside what provision.sh and the programs meant to be
governors="$(cat /sys/devices/system/cpu/cpu[0-9]*/cpufreq/scaling_governor 2> /dev/null | paste -sd ' ' -)"
verdict_if "all four cores run at full speed (governor)" "${governors:-unknown}" \
  test "$governors" = "performance performance performance performance"
for parameter in isolcpus=3 fsck.repair=yes cpufreq.default_governor=performance; do
  verdict_if "kernel command line has $parameter once" "$(grep -ow -- "$parameter" /proc/cmdline | wc -l) times" \
    test "$(grep -ow -- "$parameter" /proc/cmdline | wc -l)" = 1
done
read_line /sys/devices/system/cpu/isolated
verdict_if "core 3 is kept free for the panel" "isolated: ${LINE:-none}" test "$LINE" = 3
find_programs
for program in APP UPDATER; do
  process="${program}_PROCESS"
  read_field "/proc/${!process}/status" Cpus_allowed_list
  verdict_if "the ${program,,} may use cores 0-2" "${NUMBER:-it does not run}" test "$NUMBER" = 0-2
done
verdict_if "the panel's refresh thread has its priority and its core" \
  "$(journalctl --boot --unit=celestial-panel.service --no-pager --output=cat 2> /dev/null | grep 'refresh thread' | tail -n 1)" \
  grep -q 'runs at SCHED_FIFO priority 99 on core 3' \
  <(journalctl --boot --unit=celestial-panel.service --no-pager --output=cat 2> /dev/null | grep 'refresh thread' | tail -n 1)
warnings="$(journalctl --boot --unit=celestial-panel.service --no-pager --output=cat 2> /dev/null |
  grep -Ec 'WARNING|Suggestion|snd_bcm2835|Watchdog timeout')"
verdict_if "the panel program had nothing to complain about" "$warnings lines" test "$warnings" = 0
sound="$(grep -c '^snd_bcm2835 ' /proc/modules)"
verdict_if "the sound module is not loaded" "$sound" test "$sound" = 0
pin="$(pinctrl get 18 2> /dev/null)"
verdict_if "GPIO 18 is the panel's hardware pulse (alt5, or a5)" "${pin:-pinctrl gives no answer}" grep -Eq 'alt5|a5' <<< "$pin"
if [[ "$ten_seconds" =~ refresh_thread=([0-9]+) ]]; then
  verdict_if "the refresh thread rests between refreshes (about 65% expected, under 90%)" "${BASH_REMATCH[1]}%" \
    test "${BASH_REMATCH[1]}" -lt 90
fi
if [[ "$ten_seconds" =~ app=([0-9]+) ]]; then
  verdict_if "the app takes under 50% of a core (6 to 25% expected)" "${BASH_REMATCH[1]}%" test "${BASH_REMATCH[1]}" -lt 50
fi

read_field /proc/meminfo MemTotal
verdict_if "memory: at least 415 MB in all" "$((${NUMBER:-0} / 1024)) MB" test "$((${NUMBER:-0} / 1024))" -ge 415
read_field /proc/meminfo MemAvailable
verdict_if "memory: at least 150 MB to spare" "$((${NUMBER:-0} / 1024)) MB" test "$((${NUMBER:-0} / 1024))" -ge 150
# The most each may have used so far, in MB (estimates from the laptop, with room above them)
for limit in PANEL:8 APP:60 UPDATER:25; do
  program="${limit%:*}" process="${limit%:*}_PROCESS"
  read_field "/proc/${!process}/status" VmHWM
  verdict_if "memory: the ${program,,} never used more than ${limit#*:} MB" "$((${NUMBER:-0} / 1024)) MB" \
    test "$((${NUMBER:-0} / 1024))" -le "${limit#*:}"
done
card_swap="$(tail -n +2 /proc/swaps | grep -vc '^/dev/zram')"
verdict_if "nothing is swapped out to the card" "$card_swap swap areas outside memory" test "$card_swap" = 0
read_field /proc/vmstat oom_kill
verdict_if "nothing was killed for memory" "${NUMBER:-0}" test "${NUMBER:-0}" = 0

watchdog="$(systemctl show --property=RuntimeWatchdogUSec --value)"
verdict_if "the hardware watchdog is on, 15 s" "$watchdog, $(cat /sys/class/watchdog/watchdog0/state 2> /dev/null || echo "no watchdog0")" \
  test "$watchdog" = 15s -a "$(cat /sys/class/watchdog/watchdog0/state 2> /dev/null)" = active
verdict_if "no log on the card" "$journals_on_card files; $(journalctl --disk-usage 2> /dev/null)" test "$journals_on_card" = 0
boot_options="$(findmnt --noheadings --output OPTIONS /boot/firmware 2> /dev/null)"
verdict_if "/boot/firmware is read-only" "${boot_options:-not mounted}" grep -Eq '^ro(,|$)' <<< "$boot_options"
verdict_if "/data is there and used" "$(grep -Eo '"data_usable"[: ]*[a-z]+' /run/celestial/select.json 2> /dev/null)" \
  grep -Eq '"data_usable"[[:space:]]*:[[:space:]]*true' /run/celestial/select.json
for unit in celestial-select celestial-panel celestial-app celestial-updater; do
  state="$(systemctl is-active "$unit.service")"
  verdict_if "$unit runs" "$state" test "$state" = active
done
failed="$(systemctl list-units --failed --no-legend --plain | awk '{ print $1 }' | paste -sd ' ' -)"
verdict_if "no unit failed" "${failed:-none}" test -z "$failed"
# The chain ends at the unit itself; what it waited for stands under it
waited="$(systemd-analyze critical-chain --no-pager celestial-panel.service celestial-app.service 2> /dev/null |
  grep -Eo 'network-online\.target|time-sync\.target|NetworkManager-wait-online\.service' | sort -u | paste -sd ' ' -)"
verdict_if "the picture does not wait for the network or the clock" "${waited:-it waits for neither}" test -z "$waited"
saving="$(iw dev wlan0 get power_save 2> /dev/null || iwconfig wlan0 2> /dev/null | grep -o 'Power Management:[a-z]*')"
verdict_if "Wi-Fi power saving is off" "${saving:-unknown: neither iw nor iwconfig answers}" grep -qi 'off' <<< "$saving"
if [[ "$(id -u)" == 0 && -e /data/app/hotspot-password ]]; then
  mode="$(stat -c '%a %U' /data/app/hotspot-password)"
  verdict_if "the hotspot's password is the app's alone" "$mode" test "$mode" = "600 celestial"
fi
card_trouble="$(journalctl --dmesg --no-pager 2> /dev/null |
  grep -Eic 'mmc[0-9].*(error|timeout|timed out)|I/O error|blocked for more|EXT4-fs error')"
verdict_if "no trouble with the SD card" "$card_trouble lines in the kernel's log" test "$card_trouble" = 0

read_line "$SOC_TEMPERATURE_FILE"
verdict note "temperature: $((${LINE:-0} / 1000)) C"
verdict note "throttle flags: $(vcgencmd get_throttled 2> /dev/null || echo "vcgencmd gives no answer") (0x0 may only mean that the board has no detector)"
verdict note "start: $(systemd-analyze time 2> /dev/null | head -n 1)"
verdict note "memory limits possible (cgroup controllers): $(grep -qw memory /sys/fs/cgroup/cgroup.controllers 2> /dev/null && echo yes || echo no)"
verdict note "card's I/O scheduler: $(cat "/sys/block/mmcblk0/queue/scheduler" 2> /dev/null || echo unknown)"
verdict note "chosen in stage 2, the panel's flags: $(tr '\0' '\n' < "/proc/$PANEL_PROCESS/cmdline" 2> /dev/null | sed '0,/panel$/d' | paste -sd ' ' - | grep . || echo "none, so the defaults")"
verdict note "chosen on the way: threadirqs $(grep -qw threadirqs /proc/cmdline && echo on || echo off), the clock written $(
  [[ -e /etc/systemd/timesyncd.conf.d/90-celestial.conf ]] && echo "once an hour" || echo "as the system does")"
verdict note "crash logs kept: $(find /var/lib/systemd/pstore -type f 2> /dev/null | wc -l)"
print_verdicts
