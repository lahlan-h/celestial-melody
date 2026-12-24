# panel

The only program that touches the LED matrix. It drives the 64x64 HUB75 panel through
[hzeller/rpi-rgb-led-matrix](https://github.com/hzeller/rpi-rgb-led-matrix), listens on a Unix socket,
and asks the app for one frame at each frame boundary. With no app, or an app that has gone quiet, it
shows its one built-in picture: the boot dot, a small blue dot in the top right corner whose light
slowly rises and falls.

It is deliberately small. Everything about what to draw is the app's business; everything about when
light leaves the LEDs is here. An app that crashes, stalls or is restarted leaves the picture standing.

- [`PROTOCOL.md`](PROTOCOL.md): the socket's wire format, ordering and timing.
- `src/`: the program. `panel.cc` is the protocol loop, `matrix_display.cc` the only file that uses
  the matrix library, `simulated_display.cc` its stand-in for `--simulate`.
- `test/protocol_test.cc`: starts the program with `--simulate` and speaks the protocol to it.
- `build.sh`: builds both.

## Flags

On the device the panel runs with no flags: the defaults are the device's settings. Extra flags can be
put in `CELESTIAL_PANEL_ARGS` in `/etc/celestial/device.env`, which is how settings are compared on the
hardware.

| Flag | Default | Meaning |
|------|---------|---------|
| `--socket=PATH` | `/run/celestial/panel.sock` | Where to listen. A socket file left by an earlier run is replaced; anything else at the path is an error. |
| `--refresh-hz=N` | 150 | The rate the panel's refresh is held at. |
| `--refreshes-per-frame=N` | 5 | Refreshes each frame is shown for. The frame rate is `refresh-hz / refreshes-per-frame`: 30 a second. |
| `--pwm-lsb-ns=N` | 65 | Lit time of the dimmest colour bit, in nanoseconds. |
| `--pwm-bits=N` | 11 | Colour bits per channel. |
| `--gpio-slowdown=N` | 1 | How much the signal to the panel is slowed down. |
| `--rotate-degrees=N` | 0 | Turn the picture clockwise by 0, 90, 180 or 270 degrees, for a display that hangs another way up. Everything turns together, the boot dot included. The app and the dashboard's preview know nothing of it. |
| `--busy-wait` | off | Hold the refresh rate by spinning instead of sleeping. Only for comparing the two on the hardware. |
| `--max-temperature-c=N` | 82 | Turn the panel off when the processor reaches this; exit, to be started again, when it is 10 °C cooler. |
| `--simulate` | off | No hardware. Frame boundaries are kept with a timer, so the protocol, the statistics, off, the boot dot's timing and the temperature cut-off all behave as on the device. Needs no root and runs on any Linux. |
| `--version` | | Print the version the binary was built with and exit 0. |
| `--help` | | Print the flags and exit 0. |

`--thermal-file=PATH` also exists, for tests only: the file the temperature is read from
(`/sys/class/thermal/thermal_zone0/temp`).

A flag the panel does not know, or a value out of range, ends it with status 2 and the reason. Any
other failure to start (no socket directory, no access to the hardware) ends it with status 1.

Fixed, with no flag: 64 rows and 64 columns (the protocol's frame is that size), the hardware mapping
`adafruit-hat-pwm`, no time-dithering of the dim bits, and no dropping of privileges.

## What it says on stderr

One line when something changes, never one per frame: the refresh thread's scheduling at start, `the
app connected`, `the app is gone: <why>`, `showing the boot dot`, `showing the app's frames`,
`off: <why>`, and why it is exiting. The matrix library prints its own messages unprefixed; the panel's
begin `panel: `.

## Building and testing

```sh
docker run --rm -v "$PWD":/src -w /src debian:trixie-slim sh -c \
  'apt-get update && apt-get install -y --no-install-recommends g++ make curl ca-certificates \
   && panel/build.sh 0.0.0-test && panel/build/panel-protocol-test panel/build/panel'
```

`build.sh <version>` downloads the matrix library at one pinned commit, checks the download against a
SHA-256 recorded in the script, builds `librgbmatrix.a` with the library's own Makefile, compiles
`src/*.cc` with `-O2 -Wall -Wextra -Werror` and links `panel/build/panel` statically. It also builds
`panel/build/panel-protocol-test`. On arm64 everything is compiled for the Pi Zero 2 W's Cortex-A53;
the library's own default is `-march=native`, which would bake the build machine's processor into the
release.

The linker warns that `getpwnam` and `getgrnam` need shared libraries at run time. Both are in the
library's code for dropping privileges, which the panel does not call. The panel's own look-up of the
group `celestial` reads `/etc/group` directly for that reason.

The test needs neither hardware nor root. It takes under a minute, most of it because several of the
behaviours it checks are measured in seconds.

## How the settings were chosen

The numbers come from the measurements of the previous build on this very board (a Pi Zero 2 W with an
Adafruit RGB Matrix Bonnet), and from reading the library's source at the pinned commit.

- **`adafruit-hat-pwm`.** The bonnet has GPIO 4 and GPIO 18 soldered together, so the Pi's pulse
  hardware ends each row's lit time. A refresh thread that is delayed, or killed, can then only add
  dark. A row can never be left lit.
- **Refresh held at 150 Hz, and held by sleeping.** A panel left to refresh as fast as it could was
  seen to dim and flicker; held to a fixed rate it was steady. But the library holds a rate by spinning
  on core 3 at the highest realtime priority, and a thread that never sleeps starves the kernel's own
  work on that core, which is what the old build suffered from. `disable_busy_waiting` makes the thread
  sleep out the rest of each refresh (it sleeps to within 47 µs of the deadline and spins only that
  last stretch). This is the central change, and `--busy-wait` exists to compare against it.
- **65 ns for the dimmest bit, 11 bits, no dithering.** At the library's default of 130 ns this board
  refreshes at about 110 Hz, which visibly flickers. At 65 ns one refresh takes about 4.85 ms, so at
  150 Hz (6.67 ms) the thread sleeps for more than a quarter of every refresh. Dithering the dim bits
  in time is faster still but leaves no time to sleep. Dropping a colour bit halves the range at the
  dim end, where the brightness setting needs it.
- **Five refreshes per frame.** 30 frames a second, each shown for exactly five refreshes, was the
  setting rated best-looking for motion.
- **GPIO slowdown 1.** Every good rating on this board was at the library's default.
- **82 °C.** A backstop, not the policy: it is the app that dims the picture and turns the panel off
  as the Pi warms. The Pi's firmware begins to throttle the processor at 80 °C, so a panel still lit at
  82 °C means the app's own steps did not happen or did not help.

The process also: locks its memory (`mlockall`), with thread stacks of 256 kB so that locking does not
pin 8 MB a thread; keeps its own thread on cores 0 to 2, because the library pins the refresh thread to
core 3; blocks SIGTERM and SIGINT in every thread and takes them through a descriptor, so a signal
never interrupts a refresh; allocates nothing once it is running; sends systemd `WATCHDOG=1` with each report, once
a second, so that a panel stuck on its hardware is killed and started again; and checks at start that the refresh
thread really has `SCHED_FIFO` priority 99 on core 3, which the library itself only warns about.

## Still to be decided on the hardware

Nothing here has been run on the Pi. The protocol, the statistics and the off and temperature logic are
tested in `--simulate`; the picture itself can only be judged by looking at it. Each of these is one
flag in `CELESTIAL_PANEL_ARGS` and a `systemctl restart celestial-panel`:

- **Sleeping against spinning**: default against `--busy-wait`, same picture, comparing `late_ticks`,
  `worst_overrun_us` and core 3's load, and looking for flicker. Sleeping must be at least as steady.
- **150 Hz against 120 Hz**: `--refresh-hz=120 --refreshes-per-frame=4` is also 30 frames a second and
  leaves the thread 3.5 ms of every refresh instead of 1.8 ms. Take 120 Hz if it cannot be told from
  150 Hz by eye.
- **65 ns against 100 ns and 130 ns** for the dimmest bit: judge a dark gradient at the lowest
  brightness in a dim room, where 65 ns may be too short for the dimmest bits to light at all. Longer
  pulses make a refresh longer, so the held rate must come down with them (about 110 Hz is all this
  board manages at 130 ns): if the rate asked for cannot be kept, boundaries come late and `late_ticks`
  shows it at once.
- **Slowdown 1 against 2**: only if a full-white picture shows stray or sparkling pixels.
- **The boot dot's brightness**: `kDimmestBlue` and `kBrightestBlue` in `src/boot_dot.h` were chosen on
  paper.
- **A turned picture**: `--simulate` lights nothing, so `--rotate-degrees` has been seen by nobody. With 90
  the boot dot must sit in the bottom right corner, and with 180 in the bottom left.
- **The start-up line** `refresh thread ... runs at SCHED_FIFO priority 99 on core 3` must appear in
  the journal. A `WARNING` there means the service's sandboxing or limits took the priority away.

The matrix library also writes `/proc/sys/kernel/sched_rt_runtime_us` and core 3's frequency governor
when it starts, and exits by itself if the Pi's sound module (`snd_bcm2835`) is loaded.

## Dropping privileges

The panel stays root in this version. To change that it would need: the socket created (and its group
set) before the drop, in a directory the new user can remove it from at exit; the drop made after the
library has mapped `/dev/mem` and started the refresh thread, which keeps its realtime priority;
`LimitMEMLOCK=infinity` in the unit, because `mlockall(MCL_FUTURE)` no longer has the capability behind
it; and numeric user and group ids, because the library looks names up with `getpwnam`, which a static
binary cannot rely on. The library's own drop also leaves root's supplementary groups in place, so the
panel would have to clear them itself.

## Licence

The matrix library is free software under the GNU General Public License: its README says version 2
or any later version, and its source files name version 2. The `panel` binary links the library
statically, so this directory's program is distributed under the same terms, the GNU General Public
License version 2 or (at your option) any later version; [`COPYING`](COPYING) is the licence's text. The
source of a released binary is this directory at the release's tag, together with the library commit
that `build.sh` pins.

The rest of the repository is not linked with the library. It talks to the panel only over the socket
described in `PROTOCOL.md`.
