# Hardware acceptance: the run on the Pi

One procedure, from a blank SD card to "this can be given away". It is in the order that wastes least of your time:
stage 1 takes about a quarter of an hour and says whether the rest is worth doing.

**Only stages 0 and 1 have been gone through on a Pi.** The scripts of the later stages were run in a container
with stand-ins for the panel and the app. Numbers marked *estimated* were worked out on a laptop; pass marks marked
*proposed* are first guesses, to be argued with before the run and not after. If a script misbehaves, paste its output
back all the same.

## Stop at once, if

1. **Anything gets too hot to keep a finger on, smells, or crackles**: the supply, its plug, the Pi, the panel's cable.
   Pull the plug first, then read on.
2. **There is no picture and no answer to SSH** five minutes after power on, twice in a row (while preparing the card,
   try "It does not start" in stage 0 first).
3. **The Pi restarts by itself** while nobody touches it, or the kernel names the SD card (`mmc0 ... error`, `timeout`,
   `I/O error`). That is the fault this Pi had with earlier software, and nothing below cures it.

Unplug the display, leave it unplugged, and report what you saw, with whatever the scripts printed last. For 3, if
the Pi still answers and nothing is hot, run the survey of 1.2 first: the kernel's messages are in memory and go with
the power. There is no other build to go back to: it stays off until the cause is found. Keep the card as it is, for
its evidence.

## What you need, and how long it takes

- **An SD card**, 16 GB or more.
- The laptop with a card reader, Docker, this repository, and the SSH key.
- **An iPhone, and an Android phone if you can borrow one.** A third phone or a tablet helps once.
- The power supply and the cable that will be given away, and the housing.
- A multimeter with thin probes. A watch with seconds.
- **A room that can be made dark**, for the first minute of stage 1 and for one comparison in stage 2.
- For the music screen in 3.2 and 5.4: the three Spotify keys of the [main README](../../README.md#spotify). A new
  card has none, and without them there is nothing to link. Put them in once stage 1 is done: `open_pi`, then
  `on_pi sudoedit /etc/celestial/device.env`, then `on_pi sudo systemctl restart celestial-app.service`, and link the
  account in Settings. Without them everything else can still be tested.
- The router: you have to be able to unplug it, to unplug only its internet line, and to change its Wi-Fi password.
- For the update steps, a release in the registry: a pushed version tag. Without one leave out 3.3, 4.6 and the two
  checks for updates in 5.4, and do them before hand-over.

| Stage | At the device | Waiting | SSH connections (key touches) |
| --- | --- | --- | --- |
| [0. Prepare the card](#stage-0-prepare-the-card) | 5 min | 45 min | 2 |
| [1. A quarter of an hour](#stage-1-a-quarter-of-an-hour) | 15 min | | 1, and 1 to see that it is back |
| [2. The settings](#stage-2-the-settings-of-the-panel) | 85 min; 55 if short | | 1, or stage 1's second |
| [3. Phones, updates, Wi-Fi](#stage-3-phones-updates-wi-fi) | 100 min | 2 h and a night | 1, and 1 for each answer to paste back |
| [4. Faults and power cuts](#stage-4-faults-power-cuts-storage) | 3 h, in pieces | | 4 |
| [5. Heat and a day's run](#stage-5-heat-and-a-days-run) | 10 min | about 33 h, and up to 4 h for the garden | 1 |
| [6. Before hand-over](#stage-6-before-hand-over) | 15 min | | 1 |

All times are *estimated*; nobody has done this yet.

Do stages 0 and 1 in one evening, and send back what they print before you go on. Stage 4 destroys what is stored on the
display (photos, settings, books), so keep nothing there until it is done.

### One connection for many commands

Put these lines in the laptop's terminal once, in the repository's folder. `open_pi` makes one connection, with one
touch of the key; every `on_pi` after it goes through that connection without a touch. `sudo` still asks for its
password.

```
mkdir -p ~/celestial-acceptance
A=celestial-install/device/acceptance
OUT=~/celestial-acceptance
open_pi() { rm -f /tmp/celestial-ssh; ssh -o ControlMaster=yes -o ControlPath=/tmp/celestial-ssh -o ControlPersist=no -o ServerAliveInterval=15 -f -N pi@celestial.local; }
on_pi() { ssh -t -o ControlPath=/tmp/celestial-ssh pi@celestial.local "$@"; }
```

The connection ends when the Pi restarts or changes its network: run `open_pi` again. Without it `on_pi` still works,
with a touch each time. Every script's output is kept in `~/celestial-acceptance/`, which is what you paste back. It is
outside the repository on purpose. It holds no password and no network name; it does hold the times you were at it.

In every table, **blocks** says whether a bad answer keeps the display from being given away.

## Stage 0: prepare the card

1. On the laptop, from the committed tree: `make release-dir`.
2. Write the card and give it its first start as in [device/README.md](../README.md#from-a-blank-sd-card), steps 1
   and 2. The Imager's settings, in short: Raspberry Pi OS Lite (64-bit), hostname `celestial`, user `pi` with
   a password, your Wi-Fi and country, your time zone, SSH on with your public key only, Raspberry Pi Connect off.
3. A newly written card has a new SSH identity: `ssh-keygen -R celestial.local`, then `ssh pi@celestial.local true`
   (touch 1) and accept the identity it shows.
4. Set it up (touch 2). Answer `y` when it offers to restart the Pi:

   ```
   device/install-release.sh provision build/release build/selector | tee $OUT/0-provision.txt
   ```

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| No section "NOT DONE" near the end | Paste it back. Each line there says what is missing. | yes |
| The Pi comes back and shows a picture within about five minutes. **It is a QR code**, the display's own address: that is what it shows on your Wi-Fi until the dashboard has been opened once | *It answers SSH and stays dark:* see "Dark, but SSH answers" below. *It does neither:* see "It does not start". | yes |

**It does not start** (no dot, no SSH): the likeliest cause is a line in `config.txt`, because nobody has tried
`gpu_mem=16` without the graphics driver on this board. Put the card in the laptop, and on its small partition copy
`config.txt.before-celestial` over `config.txt` and `cmdline.txt.before-celestial` over `cmdline.txt`. If it starts
then, send that back: the panel will not run well with those, but the culprit is known.

**Dark, but SSH answers**: the Pi is well, and the panel program, the app or a cable is not. Leave `config.txt` alone:
the original brings back the sound module, with which the panel program refuses to run. Look whether the ribbon cable
sits firmly at both ends and the panel's own 5 V plug is in. Then:

```
on_pi "sudo $A/survey.sh" | tee $OUT/0-dark.txt
```

Paste it back. In it, "What the panel program said when it started" and the verdicts on `celestial-panel` and
`celestial-app` tell which of the three it is.

If you changed something in `device/` later on, step 4 again brings it to the card; what is there already stays.

**Paste back:** `0-provision.txt`, above all "Timers that remain" at its end: every line there runs by itself, and
nobody has seen the list of a real card.

## Stage 1: a quarter of an hour

Does it light, is it smooth, is it cool, can it be set up from a phone. If all four are yes, the rest is worth your
time. Do not begin 1.3 unless you can finish it: half way through, the display is off your Wi-Fi.

### 1.1 From power to picture, in the dark (2 min)

Make the room dark. Unplug the display, wait ten seconds, look at the panel and plug it in. Note the seconds until the
small dot shows and until the start-up animation begins. That is a comet and then the ringed planet; it takes about nine
seconds, and the picture comes after it.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| Completely dark until a small **blue** dot in the **top right corner** | *A row or some pixels light up before the dot:* nothing drives the pin that switches the LEDs off until the panel program runs. In `device/provision.sh`, in `configure_firmware`, under the line with `dtoverlay=disable-bt`, add `block+="gpio=18=op,dh"$'\n'`, do stage 0, step 4 again and look again. That this is how the firmware wants it written is from memory: **looking again is what finds out**. | yes: no update can change it |
| The dot is easy to see and does not light the room | Say so: its two brightnesses are in `panel/src/boot_dot.h`. | no |
| The animation follows the dot, and then comes the picture: the QR code of its own address, or the usual pictures if you have opened the dashboard before. No pass mark: nobody has measured the time | If it takes longer than a minute, send the survey of 1.2 back before going on. | no |

### 1.2 Five test pictures, and everything the Pi can say about itself (5 min)

```
open_pi
on_pi "$A/look.sh; sudo $A/survey.sh" | tee $OUT/1-first.txt
```

`look.sh` shows five pictures for 15 seconds each and asks after each whether it is right: `y`, or `n` and what is
wrong. Then the survey asks for the password and takes about a minute. **Read only the lines after "VERDICTS"**,
twice: once after the pictures and once at the end. All `good` is good; `note` lines are for the record.

For a `BAD` line after the pictures:

| BAD | What it means and what to do | Blocks |
| --- | --- | --- |
| bars: colours in another order | The panel wants another colour order. No setting for it: send a photo. | yes |
| scroll: the line of text appears at more than one height, in bright and complete copies, or in broken pieces (the QR code of stage 0 is broken too) | The panel's fifth address line does not arrive (the Bonnet's "E" pads). This panel and Bonnet are known to work together, so the pads are right: look at the cable first. Send a photo. | yes |
| bars: nothing lit, though the app says it shows something | `sudo journalctl -b -u celestial-panel` is in the survey under "What the panel program said": paste it back. | yes |
| grey or white: flicker | Do [2.1, the supply](#21-the-supply-10-min) first, then 2.3 and 2.4. | yes, if none of them cures it |
| white: sparkling or stray pixels | [2.2](#22-stray-pixels-only-if-white-or-checker-showed-any-3-min). | yes, if it does not cure it |
| gradient: uneven steps, twinkling | [2.4](#24-the-dimmest-bit-in-a-dark-room-5-min). | no |
| scroll: a faint copy in other rows | [2.4](#24-the-dimmest-bit-in-a-dark-room-5-min), and send a photo. | no, unless you see it on the usual pictures |
| scroll: jerks, or "ran smoothly" is BAD | The app came late three times in a row. Paste back; stage 2.6 says under which load. | yes |
| cool enough | 70 °C within minutes: is the housing open, is the room hot? Do not go on to stage 5 in the closed housing before this is understood. | yes |
| the thread that refreshes the LEDs rests | Near 100% it never sleeps, and the sleeping this build relies on does not work. Do 2.3 before anything else. | yes |

For a `BAD` line at the end of the survey:

| BAD | What it means and what to do | Blocks |
| --- | --- | --- |
| all four cores run at full speed | Something set the governor back. Paste back the whole survey: whether this kernel heeds `cpufreq.default_governor=performance` is one of the things to find out. | yes |
| kernel command line has ... once | 0 times: stage 0, step 4 again. Twice: `on_pi`, then edit as in device/README.md, "Changing config.txt or cmdline.txt later". | yes |
| core 3 is kept free; the app, the updater may use cores 0-2 | `isolcpus=3` did not take effect. With core 3 among them the app can disturb the picture; with a single core a photo upload holds the picture up. | yes |
| the refresh thread has its priority and its core | The picture will flicker under load. Paste back. | yes |
| the panel program had nothing to complain about | Its words are in the survey under "What the panel program said". | yes, if WARNING |
| the sound module is not loaded | `/boot/firmware/config.txt` must have `dtparam=audio=off`, and `/etc/modprobe.d/blacklist-rgb-matrix.conf` the line `blacklist snd_bcm2835`. Stage 0, step 4 again writes both. | yes |
| GPIO 18 is the panel's hardware pulse | If the picture is steady all the same, this only means that `pinctrl` words it differently: paste the line back. | no, if the picture is steady |
| the app takes under 50% of a core | The estimates for the Pi are too low, all of them. Paste back; judge by 2.6. | no |
| memory: ... in all, to spare, never used more than | The estimates again. It matters if less than 100 MB is to spare. | under 100 MB |
| nothing is swapped out to the card | There is a swap file on the card: wear, and pauses. Paste back the section "Memory". | yes |
| nothing was killed for memory | Paste back. | yes |
| the hardware watchdog is on | `/etc/systemd/system.conf.d/90-celestial-watchdog.conf` must say `RuntimeWatchdogSec=15s`. Stage 4.3 is the real test. | yes |
| no log on the card | `/etc/systemd/journald.conf.d/90-celestial.conf` must say `Storage=volatile`; it counts from the next start of the Pi. | no |
| /boot/firmware is read-only | Its line in `/etc/fstab` must have `ro` in the fourth column. | no |
| /data is there and used | The storage did not come up: paste back, with `sudo journalctl -b -u data.mount -u celestial-data-check`. | yes |
| ... runs; no unit failed | Paste back. | yes |
| the picture does not wait for the network or the clock | Without a router the display would start late or not at all. | yes |
| Wi-Fi power saving is off | Only makes the dashboard slow. If the line says "unknown", the tool is missing. | no |
| the hotspot's password is the app's alone | `sudo chown celestial:celestial /data/app/hotspot-password && sudo chmod 600 /data/app/hotspot-password`, and paste back. | yes |
| no trouble with the SD card | Another card, from stage 0. With two different cards: [stop](#stop-at-once-if). | yes |

"start: Startup is not finished yet" only means that the survey ran too soon after the start.

### 1.3 Set it up from a phone (5 to 8 min)

What the panel shows here is described in [device/README.md, "Wi-Fi setup"](../README.md#wi-fi-setup). The card already
knows your Wi-Fi from the Imager, so make it forget. On the iPhone open `http://celestial.local`: Settings, "About this
display", "Reset this display". **From here the Pi is off your Wi-Fi and SSH does not reach it** until this is done.

1. The panel shows a QR code and, in turns with it, a password in letters: the code for 20 seconds, the letters for 45.
   The letters come with the name of the Wi-Fi they are for. A code that you miss is back within 45 seconds.
2. **Scan the code with the phone's camera, first from across the room (about 3 m), then from about 1 m, then at arm's
   length.** Note from where it worked and how long it took. The phone offers to join `celestial-melody-setup`: join.
3. Within seconds the panel shows another code first, the one of the setup page. Scan it. The page opens.
4. Enter your Wi-Fi's name and password and a made-up PIN. Press Connect.
5. The panel says "JOINING YOUR WI-FI" and then shows one more code. The phone goes back to your Wi-Fi by itself; scan the code. The
   dashboard opens and asks for the PIN.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| The phone reads the first code at arm's length at least, and joins with nothing typed | *It does not read it from anywhere:* turn the room's light on, then try the letters: in the phone's Wi-Fi list choose `celestial-melody-setup`, the name above the letters, and type the 16 capitals without spaces. Note which of the two worked. | only if neither works |
| The code changes within seconds of the phone joining | The phone is on the hotspot all the same: open `http://10.42.0.1` by hand. To find out why, join the laptop to the hotspot too and run `ssh pi@10.42.0.1 cat /proc/net/arp`: good is a line for the phone with `10.42.0.`, flags `0x2` and `wlan0`. | no |
| The display is back on your Wi-Fi, and `open_pi` works again | *A red dot flashes and the first code comes back:* the name or the password was wrong; again from 2. *Neither:* unplug it and plug it in, wait six minutes and scan again. | yes |
| The PIN is asked for and lets you in | | yes |

If no phone gets in at all, the display cannot be given away, and the Pi is out of reach: no laptop gets in either.
Write the card again and repeat stage 0. Then, **before any other reset**, find out why:

```
open_pi
on_pi sudo $A/hotspot.sh start
```

It copies the Wi-Fi's profile, says what to do with the phone, watches for about twenty minutes what the Pi sees while
phones try its hotspots, and brings the Pi back to your Wi-Fi by itself. When it is back:

```
open_pi
on_pi sudo $A/hotspot.sh print | tee $OUT/1-hotspot.txt
```

**Paste back:** `1-hotspot.txt`. Until `on_pi sudo $A/hotspot.sh clean` the test goes on bringing the Pi back to that
Wi-Fi every ten minutes, which saves a reset made while the hotspot is still broken and undoes every other one. Run
`clean` once the hotspot is mended, before 1.3 is done again.

### 1.4 Touch it

Put a finger on the supply, its plug at the panel, the panel's back. Warm is right; too hot to stay on is a reason to
stop.

**Paste back after stage 1:** `1-first.txt`; the seconds to the dot and to the animation; whether anything lit before the
dot; from how far each code was read, by which phone; whether the letters could be typed; what was warm.

## Stage 2: the settings of the panel

The settings sit outside the release: no update can change them later. So they are chosen here, once, by eye. In the
housing, after the panel has been on for ten minutes. The scripts do the hiding: they show the settings in an order they
keep to themselves, ask for a rating from 1 (plainly disturbed) to 5 (nothing to fault), and say only at the end which
was which, with the panel's own numbers. Ctrl-C ends one early and keeps what was rated.

`open_pi` first. If a setting was chosen, add it to **every** set of flags in the commands that follow.

### 2.1 The supply (10 min)

First, because a weak supply looks like bad settings. The meter goes to header pins 2 (5 V) and 6 (ground), which the
Bonnet passes through, with the supply and cable that will be given away. In About this display, "Test pattern" (or on
`http://celestial.local/console`) choose `grey` at brightness 1, then `white` at 100, then go back and forth. The brightness is on Home.
With a PIN the console works once it has been entered on `http://celestial.local` in the same browser. Note three
voltages, and the current if the meter can.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| At least **4.75 V** at full white (*proposed*) | Another supply, or a shorter and thicker cable. No software cures it. | yes |

**The meter alone decides.** Whether this board can notice a low voltage at all is not known, so
`vcgencmd get_throttled` saying `throttled=0x0` proves nothing; any other value does mean a weak supply, or heat. To
find out, if you have a supply that can be turned down or a long thin cable: load it until the meter reads under 4.6 V
and run `on_pi vcgencmd get_throttled`. Still `0x0`: the board has no detector, and the dashboard's notice about the
supply can never appear.

### 2.2 Stray pixels: only if white or checker showed any (3 min)

```
on_pi sudo $A/blind.sh --pictures=white:100,checker:60,gradient:5 panel 1 15 --gpio-slowdown=1 --gpio-slowdown=2 | tee $OUT/2-slowdown.txt
```

Good: 1 without a stray pixel. Otherwise choose `--gpio-slowdown=2`, if its `late_ticks` stay near those of 1. Try 3
only if 2 still shows some; stray pixels at 3 block hand-over.

### 2.3 Sleeping or spinning (5 min)

```
on_pi sudo $A/blind.sh --pictures=grey:60,scroll:60 panel 2 20 "'' --busy-wait" | tee $OUT/2-sleeping.txt
```

`(no flags)` sleeps between refreshes, which is the design; `--busy-wait` spins. Good: `(no flags)` is rated no lower
and its `late_ticks` are not clearly higher. It stays then, because it leaves the core idle a third of the time. If
spinning is plainly better, send that back before you go on: it blocks until it is understood.

### 2.4 The dimmest bit, in a dark room (5 min)

```
on_pi sudo $A/blind.sh --pictures=gradient:1,gradient:5 panel 1 20 \
  '"--refresh-hz=120 --refreshes-per-frame=4"' \
  '"--pwm-lsb-ns=100 --refresh-hz=120 --refreshes-per-frame=4"' \
  '"--pwm-lsb-ns=130 --refresh-hz=90 --refreshes-per-frame=3"' | tee $OUT/2-dimmest-bit.txt
```

These are 65, 100 and 130 ns, each at a rate it can keep. **Never set 100 or 130 at 150 Hz**: they cannot keep it.
Good: 65 ns has even dark steps and no twinkling. Otherwise choose the lowest that has, with `late_ticks` near 0, and
leave 2.5 out: 150 Hz is then out of reach. None of this blocks.

### 2.5 150 or 120 refreshes a second (10 min)

Both show 30 frames a second. 120 leaves twice the slack for a late refresh, and about a fifth less light.

```
on_pi sudo $A/blind.sh --pictures=grey:60,white:100,scroll:60 panel 2 20 \
  '"--refresh-hz=150 --refreshes-per-frame=5"' '"--refresh-hz=120 --refreshes-per-frame=4"' | tee $OUT/2-rate.txt
```

**If you cannot tell them apart, choose 120.** Film the panel once with a phone, too: dark bands rolling through the
film are expected and no fault; you have then seen it before the recipient does.

Now write down what was chosen: a new card, as in stage 6, needs it again. Nothing chosen, nothing to do: the defaults
are 150 Hz, 5, 65 ns, slowdown 1, sleeping. For 120 Hz:

```
on_pi "sudo sed -i '/^CELESTIAL_PANEL_ARGS=/d' /etc/celestial/device.env && echo 'CELESTIAL_PANEL_ARGS=--refresh-hz=120 --refreshes-per-frame=4' | sudo tee -a /etc/celestial/device.env && sudo systemctl restart celestial-panel.service"
```

`blind.sh panel` refuses to run while that line is there; the first command in it alone takes it out again. Everything
from here on is run with the chosen settings.

### 2.6 The gate: the picture under load (32 min; 8 if short)

A large download needs a source. In a second terminal on the laptop, which has to be on the same Wi-Fi, start one that
never ends, and look up the laptop's address:

```
docker run --rm --detach --name cm-stream -p 8000:8000 node:24-trixie-slim node -e 'require("http").createServer((_, answer) => { const block = Buffer.alloc(1 << 20); const fill = () => { while (answer.write(block)); answer.once("drain", fill) }; fill() }).listen(8000)'
ipconfig getifaddr en0
```

Then, with that address (macOS may ask whether Docker may accept connections: yes):

```
on_pi sudo $A/blind.sh --pictures=scroll:60,grey:60,white:100,gradient:5,checker:60,sweep:60 loads 2 30 http://<address>:8000/ | tee $OUT/2-gate.txt
```

For each picture it runs four things in a hidden order: nothing (`quiet`), starting programs (`spawn`), a download
(`wifi`), and reading the card (`sd`). If time is short, `--pictures=scroll:60,grey:60,white:100 loads 1 30`. Stop the
source with `docker rm -f cm-stream`.

| In each line of `2-gate.txt` | Good | Blocks |
| --- | --- | --- |
| rating | 4 or 5, and at most 1 below the same picture's `quiet` (*proposed*) | yes, go to [the kernel's gate](#if-late-refreshes-can-still-be-seen) |
| `longest_repeat_run` | under 3 | yes, paste back |
| `ticks` minus `frames_shown` | near 0; *proposed:* at most 5 in an hour. A run near 10 was once the Earth picture being worked out | no |
| `major_faults` | `+0`: the panel never waited for the card | yes |
| `unanswered` | 0 (*proposed*) | no |
| `wifi: received` | over 1000 KiB a second (*estimated*), or it was not much of a load | |

`late_ticks` and `worst_overrun_us` have no mark on purpose. How many late refreshes an eye can see is not known; this
run is what ties the two together.

### 2.7 The garden, in a dark and in a lit room (10 min)

New in 0.6.0, and seen only on a laptop. On Home choose Garden. On the page Books (made-up titles will do) make three
gardens, and look at each **in the dark and with the light on, at brightness 5 and at 100**:

1. **Nearly empty:** a target of 24 and no book.
2. **At the target:** a target of 1 and one book read. All four star figures have their lines, and the great lily is
   open.
3. **Full:** one more book read. It stays like this for 5.5.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| At 100 the wall with its round gate, the grass, the faint stars still to come and the lines of the figures are all there, in both rooms | Say which vanish, in which room. Their colours are in `internal/scene/garden_ground.go` and `garden_sky.go`. | no |
| At 5 the flowers, the moon and the number still read. The wall, the grass and the faint stars may go | The same. | no |
| Nothing flickers or crawls in the dark parts, at 5 above all | Do [2.4](#24-the-dimmest-bit-in-a-dark-room-5-min) again with this in mind, and send a film. | if you see it from across the room |
| The number in the top right corner can be read across the room with the garden full | Say so. | no |

Then, with the garden full, start this and go on with the phone: every ten seconds move one of the two books to "Reading
now" or back to "Read", so that the garden opens anew each time. Then choose Weather and run it again with `weather` in
the file's name:

```
on_pi $A/loads.sh quiet 90 | tee $OUT/2-garden.txt
```

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| The picture changes within about a second of each move and opens over five, without a stutter | Paste back. | yes, if you see one |
| `longest_repeat_run` under 3, and `ticks` minus `frames_shown` no higher than with Weather | Paste back. | yes at 3 or more, if you see it |
| `app=` no more than with Weather (*estimated:* half of it while the garden stands, a quarter more while one opens) | Note both. Nobody has measured what a frame costs on the Pi. | over 50% |

**Paste back after stage 2:** the three voltages; every `2-*.txt`; the line you wrote into `device.env`; what of the
garden could not be seen in 2.7, and in which light; the film if something in it surprised you.

## Stage 3: phones, updates, Wi-Fi

`open_pi` first. Choose a place for the weather in Settings, so that the display is as busy as in daily use.

### 3.1 Twenty photos from each phone at once (10 min)

Put real photos into an album from the iPhone and the Android phone at the same time, with Planets showing, while this
runs:

```
on_pi $A/loads.sh quiet 180 | tee $OUT/3-photos.txt
```

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| All arrive, about a second each, none listed as failed, no "Try again" needed | Note the phone and what it says. | yes |
| `longest_repeat_run` at most 2; you see no stutter | Paste back. | yes at 3 or more, if you see it |
| `seconds_under_95_percent` 0, and at most 1 in 100 | Seconds in which a new release would look bad. An update is judged over a whole minute, so a few are harmless. | over 5 in 100 |
| `app_peak_memory_kb` under 60000 | The kernel may end the app at some point: paste back. | over 120000 |
| `app=` stays under about 50% | The estimate for the Pi is too low; judge by the picture. | no |

Then start adding photos on one phone, switch its Wi-Fi off half way, and add one from the other phone. Good: that one
arrives within about half a minute, and the first phone goes on by itself once it is back on the Wi-Fi.

Afterwards show Photos with the clock and the weather on it, with Planets and Weather in between, and watch for five
minutes: `on_pi $A/loads.sh quiet 300 | tee $OUT/3-slideshow.txt`. The same marks.

### 3.2 Three phones on Home (5 min)

Open the dashboard's Home on every phone you have, with music playing if Spotify is linked, and `/console` on the
laptop (with a PIN, enter it on `http://celestial.local` first, in the same browser):

```
on_pi $A/loads.sh quiet 60 | tee $OUT/3-phones.txt
```

Good: `late_ticks` and `worst_overrun_us` like in the `quiet` lines of `2-gate.txt`, and nothing to see on the panel. If
they rise and you see it: [the kernel's gate](#if-late-refreshes-can-still-be-seen). Not seen: does not block.

### 3.3 An update, three times (20 min)

Settings, "Software": check, and install, with an animation showing and the dashboard open on a phone. When it is
kept, "Go back", then "Check for updates", after which "Install now" is there again; three installs in all. Start the second from the recovery page,
`http://celestial.local:8081/`, instead. For the third, first give the schedule a time in which the display is off,
now. Start this just before the first:

```
on_pi $A/loads.sh quiet 240 | tee $OUT/3-update.txt
```

(`app=restarted` in it is right: a new release starts everything anew.)

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| The picture stays smooth during the download and the unpacking | `updater=` in `3-update.txt` says what it took; paste back. | if you see it |
| Each time, about a minute after the restart, Software names the new version and says "Installed", and so does `http://celestial.local:8081/` under "Last result" | Note the reason the page gives, and `on_pi curl -s http://localhost:8081/v1/status` | yes |
| The third time the panel lights for the trial, is kept, and goes dark again | Paste back. | yes |
| `on_pi "sudo ls /data/releases; df -m /data; pid=\$(systemctl show -p MainPID --value celestial-updater); grep VmHWM /proc/\$pid/status"`: at most two releases, updater under 25000 kB | Paste back. | no |

Once only, for the step from 0.5.4 to 0.6.0: the card has to run 0.5.4 and the registry to offer 0.6.0. After the
update add two books, set a target, put a book widget in a corner of Planets, choose Garden and give it a time in the
schedule that is now. "Go back", wait for the picture, change the brightness on 0.5.4, and install 0.6.0 again.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| On 0.5.4: the planets, with the four ordinary corners | `on_pi "journalctl -b -u celestial-app --no-pager"` | yes |
| On 0.6.0 again: both books, the target and the book widget are there. The planets show, and the garden's time is gone from the schedule: choose both again | `on_pi sudo ls -l /data/app`, and paste back. | yes, if a book is missing |

Note the time of the last check. Stage 5.4 checks again.

### 3.4 The internet gone, the Wi-Fi still there (10 min)

Pull the router's internet line. Open Weather on a phone. Then unplug the display and plug it back in.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| Once the display is plugged back in, Home says that the clock isn't set yet and sets itself from the internet, and the message goes after the line is back. Before that Home may say that the display can't reach the internet, but it can take over twenty minutes to notice, unless Spotify is linked | Paste back. | no |
| After the power cut the picture comes at the usual time, **with no wrong time on it** | Paste back. | yes |
| The Weather page says that the clock isn't set yet, and shows no current temperature | Paste back. | no |
| With Garden chosen and the line still out, the garden is there with its number, without a moon. Adding a book as read asks for the day it was finished; the search says that it can't be reached, and typing the book in works | Paste back. | yes |
| With the line back, the clock appears by itself, and the moon over the garden | `on_pi "timedatectl; systemctl status systemd-timesyncd --no-pager"` | yes |

### 3.5 A forgotten PIN, and dark means dark (65 min, mostly waiting)

Do on the phone what the PIN page says under "Forgot your PIN?", word for word: the router off, the display unplugged
and plugged back in. Before that, **switch the display off** on the dashboard, by hand and not by the schedule:
without the internet a display that has just been plugged in does not know the time, so a schedule cannot keep it
dark.

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| Off as it is, the display lights up for the code about five minutes after the start, then the letters, together 65 seconds, and again about every six minutes | None in 15 minutes: paste back `on_pi "journalctl -b -u celestial-app --no-pager"` once it is back on the Wi-Fi. | yes |
| **It stays dark after 30 minutes, or 35 if a phone is on its hotspot.** Your phone may join it by itself, because it knows the password from stage 1; leave it in the room, and do not open the setup page. Look for 15 minutes more | A display in a bedroom would light up all night. | yes |
| Unplugged and plugged in again, the code comes back. Join and scan | Paste back. | yes |
| On the hotspot open `http://10.42.0.1:8081/` and press "Check for a new version": it is not refused for a PIN (the check itself fails without the internet) | | no |
| Switch the router on again and keep the phone awake with the setup page open while it starts: silent for five minutes, the display goes back to your Wi-Fi with the old PIN. Then enter the Wi-Fi and a **new** PIN on the setup page: the display joins | Paste back. | yes |
| The new PIN works, the old one does not, the photos are still there | | yes |

Then the same with the display **on**, only as far as the first code: the usual pictures carry on, and the code and the
letters come between them. This is also the test of a router that takes longer than five minutes to start.

### 3.6 The router (10 min, and a night)

SSH is gone while the router is off; the panel tells you what you need. If it does not come back, only what the Pi wrote
down meanwhile says why, so first:

```
on_pi sudo $A/wifi.sh start
```

It writes to the card what NetworkManager and the app say, every two minutes while there is something new, and goes on
after a restart.

1. **Off for 30 minutes** while the display runs, then on. Good: the pictures never stop, no code appears, and the
   dashboard answers again within about 15 minutes.
2. **Another Wi-Fi password for ten minutes**, then the old one again. Good: the same. This is the one NetworkManager
   gives up on by itself, and the app has to ask again.
3. **Another Wi-Fi channel**, if your router lets you choose one. Good: the same.
4. **Off for a night**, then on. Good: the same in the morning.

Bad: it stays away. Wait an hour first, for it may still come; then unplug the display and plug it in, which brings it
back, but the recipient would not know. **Blocks**, for 1, 2 and 4.

After the night, or as soon as it went wrong:

```
open_pi
on_pi sudo $A/wifi.sh stop | tee $OUT/3-wifi.txt
```

This prints what was written, with "(a network)" for the names, and takes the recorder off the Pi. Look through it for
your network's name all the same before you paste it back.

### 3.7 Setup once more, with everything that can go wrong (15 min)

In Settings, "Special days", set both dates to a made-up one, 9 March 2024. Choose a test pattern. Then "Reset this
display", **with the Android phone at hand** if stage 1 was done with the iPhone.

| Do | Good | Blocks |
| --- | --- | --- |
| Watch the panel | The code replaces the test pattern within about 20 seconds | yes |
| Look at the phone that was on the hotspot in 3.5 | It does **not** join by itself: the password is new | yes |
| Join with the other phone, **by typing the letters** | It joins. Every letter is told from the others across an arm's length; note any that you or somebody else took for another | yes, if the code cannot be read either |
| On the setup page enter a wrong Wi-Fi password | A red dot flashes, the hotspot comes back, and the phone rejoins without scanning | no, if scanning again works |
| Enter the right one, scan, enter the PIN | The dashboard opens, "Special days" has no dates, no test pattern comes back | yes |

Last, on the home Wi-Fi with the PIN set, from the laptop (no SSH): a request that hangs up must not get past the PIN.

```
IP=$(ping -c 1 celestial.local | sed -n '1s/.*(\([0-9.]*\)).*/\1/p'); echo "$IP"
checked() { curl -s "http://$IP:8081/v1/status" | grep -o '"checked_at":"[^"]*"'; }
checked
for i in 1 2 3 4 5; do curl -s -o /dev/null -m 0.05 -w 'connected after %{time_connect} s, answer %{http_code}\n' -X POST -H 'X-Celestial: 1' -H 'Content-Type: application/json' -d '{}' "http://$IP:8081/v1/check"; done
checked
```

Good: the same time twice (or no time twice), **and** at least one line "connected after" with more than 0.000000 s.
Its answer is 000 (hung up first) or 401 (refused). With 0.000000 five times nothing reached the display, and the
check says nothing: run the loop again with `-m 0.2`. If the time changed, it blocks. The next day, open the dashboard
on a phone that has been let in before: good is that it does not ask for the PIN again.

### 3.8 The year's turn (5 min)

With Garden chosen and at least one book read this year. This sets the Pi's clock to a minute before the new year, and
says for the network, which is not asked meanwhile, that it is right:

```
on_pi "sudo systemctl stop systemd-timesyncd && sudo mkdir -p /run/systemd/timesync && sudo touch /run/systemd/timesync/synchronized && sudo date -s \"$(date +%Y)-12-31 23:59:00\""
```

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| At midnight, or after the new year's own piece if it is on, the garden empties over five seconds and its number is 0. What is being read stays as buds | Paste back `on_pi "date; journalctl -b -u celestial-app --no-pager"`. | yes |
| The page Books has the old year under "Other years", with its garden and its books | Paste back. | yes |
| After `on_pi sudo systemctl start systemd-timesyncd` the right date is back within a minute or so, and this year's garden with it | Unplug the display and plug it in. | no |

**Paste back after stage 3:** every `3-*.txt`; the good or bad of each table with the phone's model; the seconds and
minutes you noted.

## Stage 4: faults, power cuts, storage

**This destroys the photos, settings and books on the display.** `boots.sh` writes down how every start of the Pi goes,
so that the many power cuts below need no SSH of their own. It puts one small service on the Pi, which 4.7 takes off again.

### 4.1 Three faults on purpose (6 min)

```
open_pi
on_pi "sudo $A/boots.sh start; for fault in panel app dark; do sudo $A/faults.sh \$fault; done" | tee $OUT/4-faults.txt
```

Watch the panel: it says what to expect. Good: every verdict is `good`; when the panel hangs, the picture is back within
about 20 seconds; while the display is switched off, it stays dark although the app is killed. A `BAD` blocks, except a
temperature.

### 4.2 Fifty restarts of the picture (12 min, *estimated*)

With earlier software this Pi reset while the display was stopped and started:

```
on_pi sudo $A/cycle.sh 50 | tee $OUT/4-cycle.txt
```

Good: the last lines say `50 cycles, 0 failures`, the connection survived, and no kernel message names `mmc0`, a
timeout or an I/O error. Anything else blocks: `4-cycle.txt` then ends with the evidence that was missing last time,
and the next survey has the rest, under "What the last reset left behind".

### 4.3 The hardware watchdog and the crash log, in one (5 min)

Last on this connection, because it crashes the kernel, on purpose:

```
on_pi "echo c | sudo tee /proc/sysrq-trigger"
```

Time how long until the picture is back. Good: it restarts **by itself** within about a minute, and the first line
that 4.7 prints, which is this start's, has `crash_logs=1`. That counts only what a crash leaves; the messages that
the kernel keeps over every ordinary restart are not in it.

| Bad | What to do | Blocks |
| --- | --- | --- |
| The Pi stays dead after three minutes | The hardware watchdog does not work. Unplug it, plug it in, and paste back a new survey. | yes |
| It restarts, `crash_logs=0` | The `ramoops` line does not work on this board, or the memory does not survive the reset. A later fault would leave no trace. | no |

### 4.4 Twenty cold boots (30 min)

Unplug, wait five seconds, plug in, wait for the picture and count to twenty; twenty times. Do three of them with the
router off, and note which. Do three others in the dark and look, as in 1.1, for anything that lights before the dot:
the recorder cannot see that. No SSH. What else is good is in 4.7.

### 4.5 A damaged and a destroyed storage (25 min)

Damaged, so that the start can repair it:

```
open_pi
on_pi "sudo systemctl stop celestial-select.service && sudo systemctl stop data.mount && sudo dd if=/dev/zero of=/var/lib/celestial/data.img bs=1k count=64 conv=notrunc && sudo reboot"
```

Good: the picture comes back, and the dashboard still has the photos.

Destroyed, with noise over all of it (some minutes for 4 GiB):

```
open_pi
on_pi "sudo systemctl stop celestial-select.service && sudo systemctl stop data.mount && sudo shred --iterations=1 /var/lib/celestial/data.img && sudo reboot"
```

(`shred` stops at the end of the file. `dd` without a `count=` would go on until the card is full.)

| Good | Blocks |
| --- | --- |
| The picture comes up all the same. It is the QR code of the display's address again, until the dashboard is opened: what said that it had been is gone too | yes |
| Home says that the display can't use its memory card; "Mend it" there explains what to do, and leads to the recovery page, `http://celestial.local:8081/` | yes |
| That page says the storage could not be opened and to unplug the display first (which changes nothing here), and "Erase storage" restarts the Pi, after which everything works and is empty (and the QR code is there once more) | yes |

How long the panel stays dark during the repair and the erase has never been measured. Note it.

### 4.6 Fifty power cuts during updates (about 100 min, in as many pieces as you like)

Needs two published releases, or one and the factory copy. After 4.5 there is no PIN, which the laptop needs here; with
one, remove it in Settings, "PIN". Leave this running on the laptop, without SSH:

```
post() { curl -s -m 20 -X POST -H 'X-Celestial: 1' -H 'Content-Type: application/json' -d '{}' "http://celestial.local:8081/v1/$1"; echo; }
idle() { until curl -s -m 5 http://celestial.local:8081/v1/status | grep -q '"phase":"idle"'; do sleep 1; done; }
while true; do idle; post check; sleep 2; idle; post install; sleep 5; idle; post revert; sleep 5; done
```

Pull the power at fifty different moments and put it back each time; wait for the picture and count to twenty. **The
first ten during the download**: once a release is on the card, the loop goes back and forth without downloading. Then
just after it, during the restart, and during the minute in which a new release proves itself. Then Ctrl-C.

Good, fifty of fifty: the picture comes back. The rest is in 4.7. One that does not come back blocks.

### 4.7 What all those starts looked like (3 min)

```
open_pi
on_pi "sudo $A/boots.sh stop; sudo systemctl stop celestial-select.service && sudo systemctl stop data.mount && sudo e2fsck -fn /var/lib/celestial/data.img; echo e2fsck exit status \$?; sudo reboot" | tee $OUT/4-boots.txt
```

| Good | Bad, and what to do | Blocks |
| --- | --- | --- |
| "starts without a fault": all but those between destroying the storage and erasing it | The `BAD` line names the start and the fault. | yes |
| ... "the processor's governor" never | The panel started too early to set it, and the kernel command line did not do it either. | yes |
| ... "the release was chosen before /data was mounted" never | The order of the start is wrong: after a power cut a display could forget its settings. | yes |
| `last_result=` is `installed`, `rolled_back`, `interrupted` or `-` | Paste back. | yes |
| ... or `refused`, if `last_reason=` speaks of the clock, the internet or the update server, or a version that is still being confirmed: right after a power cut the updater turns an install down before it touches anything | Another reason: paste back. | yes |
| The seconds to the first picture are about the same, also with the router off | Something waits for the network. They count from the kernel's start: the stopwatch of 1.1, to the start of the animation, minus these is the firmware's part. | if the router matters |
| `check_from_s` to `check_to_s`: a moment, and longer only for the repair and the erase | Over 30 seconds on an ordinary start is a panel that stays dark too long. | no |
| `e2fsck exit status 0` | The power cuts damaged the storage beyond what the start repairs. | yes |

**Paste back after stage 4:** `4-faults.txt`, `4-cycle.txt`, `4-boots.txt`; the seconds of 4.3 and 4.5; which of
the starts of 4.4 had no router.

## Stage 5: heat, and a day's run

In the closed housing, where it will stand, set up as it will be given away: the reset of 3.7 and the erasing of 4.5
forgot things, so link Spotify, choose the place, set the PIN and add the photos again first. The laptop stays open,
on its charger, on the same Wi-Fi; `caffeinate` keeps it awake until you close the terminal. All four runs are one
command, which asks for the password **once, at the start**:

```
caffeinate -i -w $$ &
open_pi
on_pi sudo $A/soaks.sh | tee $OUT/5-soaks.txt
```

Wait until the first line of numbers is there; from then on it needs nobody. The runs follow each other under the
headings "=== RUN 1 of 4" to "=== RUN 4 of 4": the usual pictures, the brightest one, an idle hour, the day. Each
samples once a minute and ends with verdicts; the first two end when the temperature has moved less than half a degree
in ten minutes, or after four hours. Ctrl-C ends the run it is in, verdicts included, and the next begins. If the
laptop loses the connection, the display goes on but the runs end; what is missing can be run by itself with
`soak.sh`, whose arguments are in `soaks.sh`. If that happened in run 2, choose the test pattern "none" and your
brightness again.

### 5.1 Heat with the usual picture

Good: settles **under 65 °C** (*proposed*), "brightness never held back by heat". At 65 or more the display would dim
itself in a warmer room: open the housing's vents or lower the brightness, and paste back. Dimming here blocks.

### 5.2 Heat with the brightest picture

Good: it settles, and **the picture never goes dark**. From 70 °C the app dims it on purpose, so "brightness never held
back" may be BAD here: `brightness_cap_percent` should then be about 100 at 70 °C, 60 at 74 and 20 at 78, and rise again
within minutes of cooling. Going dark (78 °C) blocks. Note the room's temperature; a hot summer day adds its difference.

### 5.3 What is written to the card

| In run 3 | Good | Bad, and what to do | Blocks |
| --- | --- | --- | --- |
| "written to the card" | under about 5000 KiB an hour (*proposed*) | The list of files above it names who writes. | over 50000 |
| the clock file's two times | the same, or an hour apart | Written about once a minute is some 24 MB a day, which does not wear a sound card out. **Optional:** the lines below. | no |
| journal | at most 16 MB, in memory | See "no log on the card" in stage 1. | no |

To have the clock written once an hour only; it then starts up to an hour late after a power cut, until the network
sets it. Whether this system's timesyncd knows the setting is what the last command finds out: good is no line with
"Unknown".

```
on_pi "sudo mkdir -p /etc/systemd/timesyncd.conf.d && printf '[Time]\nSaveIntervalSec=1h\n' | sudo tee /etc/systemd/timesyncd.conf.d/90-celestial.conf && sudo systemctl restart systemd-timesyncd && sudo journalctl -b -u systemd-timesyncd --no-pager | grep -i unknown"
```

### 5.4 The day

Use the display as its owner will: music, photos, a schedule with a dark night. In Software, press "Check for updates"
at the start and again more than an hour later: good is that the second works too (the registry's permission has run
out by then). If it fails, unplug the display, check once more, and paste back both answers; it blocks.

Every verdict of run 4 should be `good`:

| BAD | Blocks |
| --- | --- |
| the app answered every sample; nothing was restarted | yes |
| `uptime_s` starts again in the middle: the Pi restarted | yes, [stop](#stop-at-once-if) |
| never three frames in a row repeated (one second in sixty is seen) | if you saw it |
| the panel never waited for the SD card | yes |
| nothing was killed for memory; no new crash log | yes |
| the kernel's complaints: anything but `none` | the card: yes. "voltage": back to 2.1 |

"swapped in" should hardly move and "least memory available" stay above 100 MB; `VmHWM` is each program's peak.

### 5.5 Heat with the full garden (up to 4 h, waiting)

The full garden gives about as much light as the brightest weather and less than a forest with a large clock, but it
stands for weeks. Make it as in 2.7, choose Garden at brightness 100, with the schedule off and no music playing, and:

```
open_pi
on_pi sudo $A/soak.sh 240 --until-settled | tee $OUT/5-garden.txt
```

Good: it settles **no hotter than run 2 and under 70 °C** (*proposed*), with "brightness never held back by heat" and
"never three frames in a row repeated". Dimming here blocks. Put a finger on the housing, as in 1.4, and note the room's
temperature.

**Paste back after stage 5:** from the first three runs everything after "=== at the end", and all of run 4 and of
`5-garden.txt`; the room's temperature. The two settled temperatures belong into `internal/thermal/`'s tests.

## If late refreshes can still be seen

Only if, in 2.6 or 3.2 with the best settings, a load is rated below the mark **and** its `late_ticks` are raised. In
this order, with 2.6 again after each, stopping at the first that passes:

1. **120 Hz**, if 150 was chosen: the line in 2.5.
2. **`threadirqs`** on the kernel command line. A guess: it rests on one measurement, that the card's interrupt thread
   never ran on core 3.

   ```
   on_pi "sudo mount -o remount,rw /boot/firmware && sudo sed -i '1s/\$/ threadirqs/' /boot/firmware/cmdline.txt; sudo mount -o remount,ro /boot/firmware; sudo reboot"
   ```

   Afterwards `on_pi cat /proc/cmdline` must show it once. If it does not help, take it out again:
   the same line with `'s/ threadirqs//'`.
3. **A kernel of our own**, with one change: the board's interrupts kept on cores 0 to 2. That is a piece of work of its
   own; this procedure only says when it is needed.

Never a ready-made kernel from somebody's download link, and never `idle=poll` or `force_turbo`: the display would stop
running cool.

## Stage 6: before hand-over

1. If anything in `device/` changed, provision once more from the release that will be given away, and repeat stage 1.
   The same card keeps its settings. **A new card has none of what was chosen**, and no update can bring it back. Set
   again: the line `CELESTIAL_PANEL_ARGS=` as you wrote it down in 2.5, the Spotify keys, and, if you chose them, the
   clock file of 5.3 and `threadirqs`.
2. `open_pi`, then `on_pi sudo $A/survey.sh | tee $OUT/6-last.txt`. Every verdict `good` or accepted above. The notes
   "chosen in stage 2, the panel's flags" and "chosen on the way" must be what you chose: "none, so the defaults" is wrong
   if stage 2 chose anything.
3. The Imager may have left **your Wi-Fi password in plain text** on the card. The survey says so in the section "The
   app's private files". If it does (cloud-init, which reads the file, is off by then):

   ```
   on_pi "sudo mount -o remount,rw /boot/firmware && sudo rm /boot/firmware/network-config; sudo mount -o remount,ro /boot/firmware"
   ```

4. If `hotspot.sh` of 1.3 was ever run on this card: `on_pi sudo $A/hotspot.sh clean`. Without it the reset below is
   undone within ten minutes, and your Wi-Fi's password stays on the card.
5. Delete your photos and your books, of other years too, and the target: the reset keeps them all. Choose the test
   pattern "none", and "Reset this display". Good: it shows the setup code.
6. In its new home, if the survey counted "addresses the internet could reach by IPv6" above 0: from a phone with its
   Wi-Fi **off** the display's own address must not open. If it opens, the router lets the internet in: set the
   router's IPv6 firewall, and keep a PIN on the display.

**Paste back:** `6-last.txt`.

## Where every check came from

The lists behind this procedure are not in the repository: **P** is the Pi readiness sweep, **F** the engineers' list
after the fixes, **N** what those engineers said they had not verified, **H** what the security and bug hunt could not
try without hardware, **A** the sections of this file before it was rewritten, **G** what 0.6.0 brought. Same question,
one step.

| Source | Asks | Step |
| --- | --- | --- |
| P1, F17, F32 | the app's allowed cores | 1.2 |
| P2, P35 | the app's share of a core | 1.2, 3.1 |
| P3 | slideshow with weather between: repeats, the Earth freeze | 3.1 |
| P4, P28 | seconds in which a new release would look bad | 3.1; right after a restart: 3.3, by three real trials |
| P5, F1, F3 | twenty photos from phones, two phones at once | 3.1 |
| P6 | three phones on Home | 3.2 |
| P7, P10 | memory in all and by program | 1.2 |
| P8 | no swap on the card, writeback masked | 1.2 |
| P9, F18 | cgroup controllers | 1.2, a note: nothing to do either way |
| P11, F2 | the app's peak memory with photos | 3.1 |
| P12 | the updater's memory, releases left on the card | 3.3 |
| P13 | the photo that unpacks to 400 MB is refused | left out: refused by its size before decoding, tested on the laptop, and nothing in it depends on the Pi |
| P14, P34 | swap, memory kills, restarts after a day | 5.4 |
| P15, F14, F37 | dark until the dot, seconds to it | by eye in 1.1 and in three of 4.4's starts; the seconds of all twenty by the recorder in 4.4 |
| P16, F13, F31 | the governor after cold boots | 1.2, 4.7 |
| P17 | the panel's start-up lines, core 3, GPIO 18 | 1.2 |
| P18 | the refresh thread's cost | 1.2 |
| P19 | the matrix library's own demo | left out: it needs a compiler and a download on the Pi. The five pictures of 1.2 ask the same; if one is plainly wrong, a photo of it comes first |
| P20 | white and checker, slowdown 2 | 1.2, 2.2, 2.6 |
| P21, F21 | the dimmest bit, ghosts of bright text | 1.2, 2.4 |
| P22, F40 | scroll, quiet and under a download; 150 or 120 Hz | 2.5, 2.6 |
| P23 | off: no refresh thread, cooler, back in about 3 s | 4.1 |
| P24, F15, F38 | the voltage at full white | 2.1 |
| P25, P32, F26 | heat with the usual and the brightest picture, the dimming | 5.1, 5.2 |
| P26, F12 | the panel's own watchdog | 4.1 (after 15 s, not 10) |
| P27 | pass marks are proposals | marked *proposed* |
| P29, F22, F39 | installs while watching, one of them from the recovery page | 3.3 |
| P30 | the start's length, nothing waits for the network | 1.1, 1.2, 4.4 |
| P31 | twenty cold starts, some during an install | 4.4, 4.6 |
| P33, F16 | the board's own under-voltage flag | 2.1; a note in 1.2 and 5.4 |
| P36 | the journal's size and place | 1.2, 5.3. `/var/log/journal` may exist all the same; the survey looks whether it is used |
| P37, F20, F41 | writes in an idle hour, the clock file | 5.3 |
| P38 | complaints about the card | 1.2, 4.2, 5.4 |
| P39, F10, F35 | the router off, on another channel, off for a night | 3.6 |
| P40, F27, F28 | the internet gone, also at a start; the clock not set | 3.4 |
| P41 | what runs by itself | stage 0; the survey's "Timers" and "Services running" |
| F4 | a phone that goes away in the middle of an upload | 3.1 |
| F5, F6, F33 | scanning the codes with both phones, the change of code | 1.3, 3.7 |
| F7 | who may read the hotspot's password | 1.2 (again in stage 6, once there is one) |
| F8, F34 | the forgotten PIN | 3.5 |
| F9 | the router refuses the password for a while | 3.6 |
| F11 | wrong Wi-Fi details | 3.7 |
| F19 | the card's I/O scheduler | 1.2, a note: the updater's low priority for the card counts only with `[bfq]` |
| F23 | the update loop needs the PIN to be off | 4.6 |
| F24 | an app restart in the dark | 4.1 |
| F25 | an update while the schedule has it off | 3.3 |
| F29 | the storage unusable: what Home says, the recovery page | 4.5 |
| F30 | the kernel command line | 1.2 |
| F36, F45 | reset with dates set and a test pattern on | 3.7 |
| F42 | no "Watchdog timeout" after an hour | stage 6's survey, and "nothing was restarted" in 5.4 |
| F43, F44 | the recovery page and the PIN; on the hotspot | 3.7; 3.5 |
| F46 | a phone from before the reset does not rejoin | 3.7 |
| N | time and memory with real phone photos | 3.1 |
| N | five crashes in a row, then the release before | left out: run in the container; making a release crash on the Pi adds nothing but wear on your time |
| N | setup on a card that takes no writes | left out: rare, and 4.5 shows the storage page; the app's tests cover the refusal |
| N | whether the updater's low weights keep the picture smoother | 3.3, by eye |
| N | the GitHub release workflow | not the Pi's: the first published release, which 3.3 needs |
| H | the hotspot, NetworkManager and polkit on a real radio | 1.3, 3.5, 3.7 |
| H | whether phones keep their session | 3.7, the next day |
| H | the registry's permission after an hour | 5.4 |
| H | whether the internet reaches the display by IPv6 | stage 6 |
| H | how long the check, a repair and an erase take; the loop device that early in the start | 4.5, 4.7 |
| H | the panel program on the real matrix hardware | 1.2, 5.4 |
| H | does the closed housing cool again on a hot day | 5.2 gives the difference to the room; a hot day itself: only a hot day can tell |
| H | the hardware watchdog when the card stops answering | left out: it cannot be provoked safely. 4.3 tests the watchdog with a dead kernel |
| H | a completely full card | left out: the container fills it, and a real card adds nothing |
| H | certificates and time zone rules years from now | left out: no test of today can tell |
| A1 | after the first restart | 1.1, 1.2, 4.1, 4.3, 5.3; the phone's film: 2.5 |
| A2, A3 | the settings; every picture under every load | 2.2 to 2.6, 3.2, 3.3 |
| A4, A5 | twenty-four hours; heat | 5 |
| A6, A7 | fifty restarts; storage and power cuts | 4.2, 4.4 to 4.7 |
| A8, A9 | the supply; the gate for the kernel | 2.1; "If late refreshes can still be seen" |
| G | the garden in LEDs and its cost; the update and back; no clock; the year's turn; heat | 2.7; 3.3; 3.4; 3.8; 5.5 |
