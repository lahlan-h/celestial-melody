# Hardware acceptance

The procedure that decides, on the real device in its housing, whether the display is good enough to hand
over, and with which settings. It exists because the kernel, its command line and the panel's settings sit
outside the release: they cannot be changed by an update afterwards.

**None of this has been run.** The scripts were exercised in a container against a canned `/api/status`;
`loads.sh wifi`, `loads.sh sd`, `blind.sh loads` and most of `survey.sh` need the Pi and have never run at
all. If a script
misbehaves, its output is still worth sending back.

A pass number marked **proposed** is a first guess: change it before the run if you disagree, not after
seeing the result.

## Conventions

- Commands starting `ssh` run on the laptop. Every SSH connection needs a touch of the key, so the long
  ones are one connection each, with the output kept by `tee`.
- The scripts are on the Pi in `~/celestial-install/device/acceptance/` after `install-release.sh`.
- Pictures are chosen on the test console, `http://celestial.local/console` (test pattern and brightness), or
  with the command below. A test pattern overrides everything else the display would show, except the QR codes
  while it is being set up; "none", or an empty `scene`, ends it. Once a PIN is set, enter it on the dashboard
  first, and run the command on the Pi itself, with `localhost` in place of `celestial.local`.

  ```
  curl -H 'X-Celestial: 1' -H 'Content-Type: application/json' \
    -d '{"scene":"white","brightness":100}' http://celestial.local/api/display
  ```

  The scenes used here: `grey`, `white`, `gradient`, `checker`, `sweep`, `scroll`.
- Panel settings are flags of the panel program: `--refresh-hz`, `--refreshes-per-frame`, `--pwm-lsb-ns`,
  `--gpio-slowdown`, `--busy-wait`. To run with a setting, put it in `/etc/celestial/device.env` as
  `CELESTIAL_PANEL_ARGS=...` and `sudo systemctl restart celestial-panel.service`. `blind.sh panel` does
  this for a comparison without touching the file.
- **Blind** means you do not know which condition is showing when you rate it. `blind.sh` runs the
  conditions in an order it keeps to itself, asks for a rating from 1 (plainly disturbed) to 5 (nothing to
  fault) after each, and prints which was which only at the end.

The numbers the scripts print come from the panel's report, once a second (`panel/PROTOCOL.md`, STATS):

| Number | Meaning |
| --- | --- |
| `ticks` | Frame boundaries in the second: 30 at 150 Hz / 5 and at 120 Hz / 4. |
| `frames_shown` | Boundaries at which a new frame was shown. `ticks - frames_shown` is the frames repeated. |
| `late_ticks` | Boundaries the panel program saw more than 1 ms late. Nearly always the refresh thread was held up, which is what shows as flicker. |
| `worst_overrun_us` | The longest such delay. |
| `longest_repeat_run` | Most boundaries in a row without a new frame: the app was late. One repeat is a 33 ms pause. |
| `major_faults` | Times the panel waited for the SD card to read its own memory back. Must never rise. |

`loads.sh` and `blind.sh` add up every second of a run. `soak.sh` takes one sample a minute, so it sees one
second in sixty: it is for trends over hours, not for counting.

## 1. After the first restart

Nothing that `provision.sh` set could be checked without the Pi. Run

```
ssh -t pi@celestial.local sudo celestial-install/device/acceptance/survey.sh | tee survey.txt
```

and check, in its output:

| What | Pass |
| --- | --- |
| The Pi started at all with `gpu_mem=16` and without the graphics overlay | It answers. If not: `device/README.md`, "Changing config.txt". |
| "How it was booted": kernel command line, isolated cores | `isolcpus=3` and `cpufreq.default_governor=performance` are there; isolated: `3` |
| "Memory": total memory | More than the stock system had (the old survey is the comparison). Record it. |
| "Processor": governor | `performance` on all four cores while the panel runs |
| "Supply and throttling" | Record it. **`0x0` says nothing about the supply here**: whether this board can notice a low voltage at all is not known. The multimeter in section 8 decides. |
| "The panel's and the app's threads": `Cpus_allowed_list` | `0-2` for `app` and `updater`. With one core a photo upload would hold the picture up; with core 3 among them the app could run beside the refresh thread. |
| "How it was booted": cgroup controllers | Record it. If `memory` is listed, see `MemoryMax=` in `device/README.md`; if not, there is nothing to do. |
| "SD card": I/O scheduler | Record it. The updater's `IOWeight=` only counts if `[bfq]` is the one in brackets. |
| The sound module | `snd_bcm2835` is not in the list of modules |
| "GPIO 18" | `alt5` while the panel runs (the Bonnet's hardware pulse) |
| "Hardware watchdog" | Running, 15 s |
| "Units that failed" | None |
| "celestial" | The four units active; `select.json` names a release; `/data` mounted, `data_usable` true |
| "Wi-Fi" | Power save: off |
| "Timers" | **Send this list back.** Every line is something that runs by itself. |
| `findmnt /boot/firmware` | `ro` among the options |

Then five things by hand:

1. **Power to dot.** Pull the power, put it back, and time with a stopwatch until the dot shows, and until
   the picture shows. Record both, and the output of `systemd-analyze`. There is no pass number:
   nobody has measured it yet.
   **Do one of these cold boots in a dark room and watch the panel from the moment the power comes on.** Until the
   panel program starts, nothing drives the pin that switches the LEDs off. Pass: the panel is dark until the dot.
   If rows or pixels light up before it, add `gpio=18=op,dh` to the celestial block in `configure_firmware` of
   `provision.sh`, provision again, and look again: the pin is then held at "off" from the firmware on. It has to
   be done before the display is given away, because no update can change it.
2. **The crash log and the watchdog, in one test.** `ssh -t pi@celestial.local 'echo c | sudo tee /proc/sysrq-trigger'`
   crashes the kernel on purpose. Pass: the Pi restarts by itself within about a minute (the watchdog; time
   it), and afterwards `sudo ls -l /var/lib/systemd/pstore/` shows files from the crash. If the Pi stays
   dead, the watchdog does not work; if it restarts and the directory is empty, the crash log does not.
3. **The panel's watchdog.** `ssh -t pi@celestial.local 'sudo kill -STOP $(systemctl show -p MainPID --value celestial-panel)'`
   hangs the panel program. Pass: the picture is back by itself within about 20 seconds, and
   `journalctl -u celestial-panel` says `Watchdog timeout`.
4. **Writes when idle.** `stat -c %y /var/lib/systemd/timesync/clock` twice, two minutes apart, with the clock
   set from the network. Good: the same time twice, or a step of an hour. If it moved within the two minutes,
   systemd-timesyncd writes to the card about once a minute, some 24 MB a day. That does not wear a sound card out,
   so this is a choice and not a fault: `SaveIntervalSec=1h` under `[Time]` in
   `/etc/systemd/timesyncd.conf.d/90-celestial.conf` makes it once an hour, and the clock then starts up to an
   hour late after a power cut, until the network sets it. Check with `systemd-analyze cat-config systemd/timesyncd.conf`.
5. **Phone camera.** Film the panel once. Dark bands rolling through the picture are expected at a held
   120 to 150 Hz and are not a failure; it is so that you have seen it before the recipient does.

## 2. First light: the settings

On a quiet Pi, in the housing, warm (after ten minutes of `white`). One variable at a time, starting from
the panel's defaults: 150 Hz, 5 refreshes per frame, 65 ns, slowdown 1, sleeping.

1. **Slowdown 1 or 2.** Look at `white`, `checker` and `gradient` with `--gpio-slowdown=1`, then `=2`.
   Pass: the lowest value with no stray or sparkling pixels on any of the three. Try 3 only if 2 shows
   faults. Each step costs slack, so 1 is wanted.
2. **Dimmest bit: 65, 100 or 130 ns.** `gradient` at the lowest brightness the test console offers, in a dim
   room. A longer bit makes a refresh longer (about 4.9, 7.1 and 9.0 ms), so each is judged at a rate it can keep. At
   150 Hz the two longer ones would run unheld and flicker for that reason alone:

   | Bit | Flags |
   | --- | --- |
   | 65 ns | none, or `--refresh-hz=120 --refreshes-per-frame=4` |
   | 100 ns | `--pwm-lsb-ns=100 --refresh-hz=120 --refreshes-per-frame=4` |
   | 130 ns | `--pwm-lsb-ns=130 --refresh-hz=90 --refreshes-per-frame=3` |

   Pass: the lowest value at which the dark end of the gradient is even, with no sparkle and no missing steps, and
   whose `late_ticks` stay near 0. If that is not 65 ns, leave out step 4: 150 Hz is then out of reach.

Steps 3 and 4 use `blind.sh panel`, which wants no `CELESTIAL_PANEL_ARGS` in `device.env`: comment the line
out first, and add the flags chosen in steps 1 and 2 to **every** condition in the commands below.

3. **Sleeping or spinning.** The design holds the refresh rate by sleeping; `--busy-wait` spins instead.
   With `grey`, then `scroll`:

   ```
   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/blind.sh panel 2 20 "'' --busy-wait" | tee busy-wait.txt
   ```

   Pass: sleeping is rated no lower than spinning, and its `late_ticks` are not clearly higher. Then sleeping stays,
   because it leaves the core idle between refreshes. If spinning is plainly better, that is a finding to
   send back before going on.
4. **150 Hz / 5 or 120 Hz / 4.** Both are 30 frames a second; 120 Hz has more slack (about 3.5 ms against
   1.8 ms), about a fifth less light, and should leave core 3 about half busy instead of about two thirds
   (predictions: `survey.sh` shows the thread's share). With `grey`, `white` and `scroll`:

   ```
   ssh -t pi@celestial.local sudo celestial-install/device/acceptance/blind.sh panel 2 20 \
     '"--refresh-hz=150 --refreshes-per-frame=5"' '"--refresh-hz=120 --refreshes-per-frame=4"' | tee rate.txt
   ```

   The rule: **ship 120 if you cannot tell them apart blind.**

Write the chosen flags into `/etc/celestial/device.env` as `CELESTIAL_PANEL_ARGS`, restart the panel, and
record the line. Everything below is run with it.

## 3. The gate: every picture under every load

For each of the six pictures (`grey`; `white` at brightness 100; `gradient` at the lowest brightness;
`checker`; `sweep`; `scroll`), two rounds, blind:

```
ssh -t pi@celestial.local sudo celestial-install/device/acceptance/blind.sh loads 2 30 <url> | tee gate-<picture>.txt
```

`<url>` is a large file on a fast server, ideally on your own network (the download goes to `/dev/null`).
Each round runs four loads in a hidden order: `quiet`; `spawn` (starting processes and nothing else);
`wifi` (one process downloading); `sd` (one process reading the card directly). They are separate so that
a disturbance can be put down to one cause.

Then the two loads that cannot be hidden, for each picture, 30 seconds each with `loads.sh quiet 30`
running to collect the numbers:

- **The test console open** on a phone, with its preview running.
- **An update**: start an install on the recovery page (`http://celestial.local:8081/`) and watch the panel
  until the new release has confirmed.

Pass, for every picture:

| What | Pass |
| --- | --- |
| Rating under each load, both rounds | 4 or 5, and not more than 1 below the same picture's `quiet` rating (**proposed**) |
| `longest_repeat_run` | Under 3 ("no run of three") |
| Frames repeated (`ticks - frames_shown`) | A handful an hour; **proposed:** at most 5 in an hour, so 0 in most 30 s runs |
| `major_faults` | `+0` |
| `unanswered` | 0 (**proposed**) |
| `under_voltage` | For information: a `1` means a weak supply, a `0` proves nothing (section 8) |

`late_ticks` and `worst_overrun_us` have no pass number on purpose. The old measurements (49 late refreshes
in 20 s under load, none to one in 10 s when quiet) were never tied to what the eye sees; this run is what
ties them. Record them beside every rating: if a load is rated lower and its `late_ticks` are higher, that
is the likely cause, and section 9 is what to do.

## 4. Twenty-four hours

With the chosen settings, in the housing. `scroll` for most of it, the test console open for part of it,
and one hour of `white` at brightness 100.

```
ssh pi@celestial.local celestial-install/device/acceptance/soak.sh 1440 | tee soak-24h.csv
```

Pass:

| What | Pass |
| --- | --- |
| The Pi | Did not restart: `uptime_s` only rises |
| The app | No sample says `no answer` (**proposed**) |
| `systemctl show -p NRestarts celestial-panel celestial-app celestial-updater` afterwards | All 0 (**proposed**) |
| `major_faults` | The same in the last sample as in the first |
| `longest_repeat_run` | Under 3 in every sample |
| `under_voltage`, and `sudo journalctl -k \| grep -ci voltage` afterwards | For information: anything but `0` means a weak supply, `0` proves nothing (section 8) |
| `sudo ls /var/lib/systemd/pstore/` afterwards | Nothing new (**proposed**) |

Also record `free -m` and the output of `survey.sh` at the end, for the memory and swap figures.

## 5. Heat

In the closed housing, `white` at brightness 100, until the temperature stops rising:

```
ssh pi@celestial.local celestial-install/device/acceptance/soak.sh 240 | tee soak-heat.csv
```

The last column is the SoC temperature now minus ten minutes ago, in thousandths of a degree. The soak is
over when it has stayed **under 500 (0.5 °C in 10 minutes)** for three samples in a row; stop it
with Ctrl-C, or let it run on if it has not got there.

Pass: it gets there; the picture never goes dark (the panel switches
itself off at its own limit). Record the temperature it settles at, and the brightness the app has by then, since the
app turns the brightness down before the panel's own limit (82 °C) is reached.

## 6. Fifty restarts

The old resets (the SD card going silent) came while the display was being stopped and started. With a new
card, and the kernel's messages arriving on the laptop as they are printed:

```
ssh -t pi@celestial.local sudo celestial-install/device/acceptance/cycle.sh 50 | tee cycle.log
```

Pass: the last line says `50 cycles, 0 failures`; the Pi did not reset (the
connection survived); no kernel message names `mmc0`, a timeout or an I/O error. If the Pi does reset, the
last lines of `cycle.log` and, after it is back, `/var/lib/systemd/pstore/` are the evidence that was
missing last time.

## 7. Storage and power cuts

These destroy what is in `/data`. Do them before anything worth keeping is stored there.

1. **Twenty cold boots.** Pull the power and put it back twenty times. After each:

   ```
   ssh pi@celestial.local 'cat /run/celestial/select.json; systemctl show -p ActiveEnterTimestampMonotonic data.mount celestial-select.service; cat /sys/devices/system/cpu/cpu*/cpufreq/scaling_governor'
   ```

   Pass, twenty of twenty: `data_usable` is true, the select unit's time is later than the
   mount's, and the last four lines are `performance`. The panel sets that governor once, as it starts, and says
   nothing if it is too early to work; `cpufreq.default_governor=performance` on the kernel command line is there
   for that boot. That this kernel heeds it could not be checked here. If any boot shows another governor, send the
   output of `cat /proc/cmdline` along with the four lines.
2. **A damaged filesystem.**

   ```
   ssh -t pi@celestial.local 'sudo systemctl stop celestial-select.service && sudo systemctl stop data.mount &&
     sudo dd if=/dev/zero of=/var/lib/celestial/data.img bs=1k count=64 conv=notrunc && sudo reboot'
   ```

   Pass: after the restart `/data` is mounted with what was in it, and
   `journalctl -b -u celestial-data-check` shows the repair.
3. **A destroyed filesystem.** Noise over the whole image; a few minutes for 4 GiB:

   ```
   ssh -t pi@celestial.local 'sudo systemctl stop celestial-select.service && sudo systemctl stop data.mount &&
     sudo shred --iterations=1 /var/lib/celestial/data.img && sudo reboot'
   ```

   (`shred` stops at the end of the file. `dd` without a `count=` would go on until the card is full.)
   Pass: the picture comes up anyway, from the factory copy; the recovery page says the storage could not be
   opened and to unplug the display first, which changes nothing here; "erase storage" there restarts the Pi,
   and afterwards `/data` is mounted, empty, and `data_usable` is
   true. (Noise over only the start of the image is a third case: `e2fsck` then saves an empty filesystem,
   and the device puts its directories back and carries on.)
4. **Fifty power cuts during updates.** Needs two published releases, so that there is always something to
   install or to go back to. No PIN may be set, or the laptop is refused. On the laptop, leave this running (never
   run against a real device yet):

   ```
   post() { curl -s -m 20 -X POST -H 'X-Celestial: 1' -H 'Content-Type: application/json' -d '{}' "http://celestial.local:8081/v1/$1"; echo; }
   idle() { until curl -s -m 5 http://celestial.local:8081/v1/status | grep -q '"phase":"idle"'; do sleep 1; done; }
   while true; do idle; post install; sleep 5; idle; post revert; sleep 5; done
   ```

   Do the cuts **during the download first**, ten of them. An unfinished download starts from nothing each
   time, but once the release has been installed the loop goes back and forth between the two copies on the
   card without downloading again.

   Pull the power at fifty different moments, spread over the loop: during the download, just after it,
   during the restart, during the minute or so in which a new release confirms. Each time put the power
   back and wait for the picture.

   Pass, fifty of fifty: the picture comes back; `curl http://celestial.local:8081/v1/status` answers,
   names a running release, and its `last_result` is `installed`, `rolled_back` or `interrupted` with a
   reason. Then stop the loop and check the filesystem:

   ```
   ssh -t pi@celestial.local 'sudo systemctl stop celestial-select.service && sudo systemctl stop data.mount &&
     sudo e2fsck -fn /var/lib/celestial/data.img; echo "e2fsck exit status $?"; sudo reboot'
   ```

   Pass: `e2fsck exit status 0`.

## 8. The supply

A multimeter on header pins 2 (5 V) and 6 (ground), which the Bonnet passes through, with the supply and the cable
that will be given away and the housing closed as far as the probes allow. Read it with `grey`
at the lowest brightness; then with `white` at brightness 100; then while switching between the two.

**Pass: at least 4.75 V at the pins during full white (proposed).** Record all three readings. This reading alone
decides. The Pi's own flags (`vcgencmd get_throttled`, `under_voltage`, "voltage" in the kernel's log) are
information: a flag that is set means a weak supply, but boards of the Zero range may have no detector, and then
the flags are clear whatever the supply does. To find out, if you have a supply that can be turned down or a long
thin cable: load it until the meter reads under 4.6 V and run `vcgencmd get_throttled`. If it still says `throttled=0x0`, this
board has no detector, and the dashboard's notice about the power supply can never appear.

A sag here shows as flicker that no setting removes; the
cure is the supply or the cable, not the software.

## 9. If late refreshes under load can still be seen

This is the gate for the kernel. It applies if, in section 3 with the best stock settings, a load (`spawn`,
`wifi`, `sd`, the test console, an update) is rated below the pass mark and its `late_ticks` are raised.
In this order, running section 3 again after each step and stopping at the first that passes:

1. **120 Hz / 4**, if 150 Hz / 5 was chosen in section 2. More slack for the same delay.
2. **`threadirqs`** on the kernel command line. One restart, and a hypothesis only: it rests on one
   measurement, that the SD card's already-threaded interrupt handler never ran on core 3.

   ```
   sudo mount -o remount,rw /boot/firmware
   sudo sed -i '1s/$/ threadirqs/' /boot/firmware/cmdline.txt
   sudo mount -o remount,ro /boot/firmware && sudo reboot
   ```

   Check with `cat /proc/cmdline`. If it does not help, take it out again the same way.
3. **A kernel built here** from Raspberry Pi's own `rpi-6.18.y` source with exactly one change: the patch
   that routes the peripheral interrupts to cores 0 to 2. That is a piece of work of its own, outside this
   folder; this procedure only says when it is needed.

Never:

- the prebuilt kernel from a third party's download link: nobody can say what is in it;
- `idle=poll` (or `force_turbo`): it spins every idle core, and the device stops running cool.

Whatever the outcome, the kernel then stays as accepted: the apt timers are masked so that nothing replaces
it.

## What to send back

`survey.txt`; the timers list; the two times and `systemd-analyze` from section 1; `busy-wait.txt`,
`rate.txt` and the chosen `CELESTIAL_PANEL_ARGS`; the six `gate-<picture>.txt` and the notes on the two
open loads; `soak-24h.csv`; `soak-heat.csv` with the settled temperature; `cycle.log`; the results of
section 7 with the `e2fsck` output; the three voltages; and anything in `/var/lib/systemd/pstore/`.
