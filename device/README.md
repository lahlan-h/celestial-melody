# device/

Everything that turns a freshly flashed SD card into the celestial-melody device, and the tools for the
hardware acceptance run.

**Nothing in this folder has been run on a real Raspberry Pi.** It was written from documentation and
source code (listed at the end) and checked in a Debian trixie container with the same systemd as the Pi.
[What has and has not been checked](#what-has-and-has-not-been-checked) says exactly where that line is.

| Path | What it is |
| --- | --- |
| `provision.sh` | Run once on the Pi: sets the system up and installs the factory copy of the release. |
| `install-release.sh` | Run on the laptop: copies everything to the Pi over one SSH connection and runs `provision.sh`. |
| `refuse-v0.2.3-card.sh` | Run by both of them first: stops the setup on a card that is set up for v0.2.3. |
| `units/` | The systemd units. Their names are a contract with the selector and the updater. |
| `helpers/` | Five small shell scripts the units run. Installed once beside the selector and never updated. |
| `acceptance/` | The hardware acceptance procedure (`acceptance/README.md`) and its scripts. |
| `test/` | `test/run.sh` checks this folder in a container. Not copied to the Pi. |

## From a blank SD card

### 1. Write the card

Use Raspberry Pi Imager, version 2 or later. Device: Raspberry Pi Zero 2 W. System: **Raspberry Pi OS
Lite (64-bit)**, the Debian 13 "trixie" release. In the Imager's customisation settings set:

- **Hostname:** `celestial` (the device is then `celestial.local` on the network).
- **User:** a user name and a password. The examples here use `pi`. The password is what `sudo` asks for.
- **Wi-Fi:** the network's name, its password, and the country.
- **Time zone and keyboard:** yours.
- **SSH:** on, public-key authentication only, with your public key pasted in.
- Raspberry Pi Connect: off.

The Imager writes these as cloud-init files on the boot partition, and cloud-init applies them at the first
boot. The Wi-Fi settings end up in `/etc/netplan/`; `provision.sh` moves them into a NetworkManager connection
that the display itself can forget (see [Wi-Fi setup](#wi-fi-setup)).

### 2. First boot

Put the card in, power the Pi, and wait about three minutes: the first boot grows the root filesystem to
fill the card and runs cloud-init. Then check that it answers:

```
ssh pi@celestial.local true
```

### 3. Provision

Two things come from the project's build, both for linux/arm64: a **release directory** (the files `app`,
`panel`, `updater`, `VERSION` and `MANIFEST`) and the **selector** binary. `make release-dir` builds both,
as `build/release` and `build/selector`. Then, on the laptop:

```
device/install-release.sh provision build/release build/selector
```

It opens one SSH connection (one touch of a hardware key), copies the release, the selector and this folder
to `~/celestial-install` on the Pi, and runs `sudo celestial-install/device/provision.sh` there. `sudo`
asks for the password in the same terminal. The data filesystem is 4 GiB unless `--data-size=<GiB>` is
given. At the end it offers to restart the Pi; the setup is not complete until it has restarted.

Both scripts refuse a card that is [set up for v0.2.3](#going-back-to-v023), before anything is copied to it
or changed on it. `provision.sh` also refuses to run on anything but a Raspberry Pi with Debian trixie arm64
(unless `--force`), checks the release against its MANIFEST and runs each program's `--version` before it
changes anything, and says what it does at every step. It can be run again at any time: a step that is
already done says so and changes nothing, and an existing data filesystem is never touched.

### 4. After the restart

The panel should show its dim dot early in the boot, and once the app runs a start-up animation of about nine
seconds and then the picture (how many seconds after power is one of the things to measure). On your Wi-Fi that
picture is a QR code with the display's own address, until the dashboard has been opened once. Then go on with stage 1 of
[acceptance/README.md](acceptance/README.md#stage-1-a-quarter-of-an-hour): it confirms what could not be checked without
the Pi, and runs the survey itself.

## What provision.sh changes, and why

| Step | What | Why |
| --- | --- | --- |
| User | System user and group `celestial`, no login shell. | The app runs as this user; the panel and the updater run as root. |
| Programs | `/usr/local/lib/celestial/selector` and the helper scripts. | The frozen part: no update ever replaces it. |
| Factory release | `/usr/local/lib/celestial/factory/`, verified against its MANIFEST. `DIGEST` is written as `factory` if the release has none. | The release that always exists, whatever happens to `/data`. |
| Settings | `/etc/celestial/device.env`, mode 0600, every key commented out; left alone if it exists. | Read by the three release units. |
| Kernel command line | Adds `isolcpus=3` and `cpufreq.default_governor=performance`; keeps `fsck.repair=yes`. Original kept as `cmdline.txt.before-celestial`. | The matrix library pins its refresh thread to core 3; `isolcpus` keeps ordinary programs off it. The governor is for a boot in which the panel starts too early to set it, see below. |
| `config.txt`: sound | `dtparam=audio=on` becomes `dtparam=audio=off`. | The Pi's sound uses the PWM hardware that the matrix library times the panel with; the library refuses to start while the sound module is loaded. |
| `config.txt`: graphics | `dtoverlay=vc4-kms-v3d` is commented out (`#celestial# ` in front). | The device has no screen. The overlay loads the graphics driver, which reserves memory (CMA) on a 512 MB board for nothing. |
| `config.txt`: `gpu_mem=16` | Only if `start_cd.elf` and `fixup_cd.dat` are on the boot partition. | Gives the memory the firmware keeps for graphics back to Linux. 16 selects the cut-down firmware, which must be there or the Pi does not start; hence the check. |
| `config.txt`: Bluetooth | `dtoverlay=disable-bt`; `bluetooth.service` and `hciuart.service` disabled if present. | Not used. One less radio and one less source of interrupts. |
| `config.txt`: crash log | `dtoverlay=ramoops,total-size=0x20000,console-size=0x10000` | Keeps the kernel's last messages in 128 KiB of memory across a reset. After the restart they are in `/var/lib/systemd/pstore/`. The old resets left nothing behind; this is so the next one does. |
| Sound module | `/etc/modprobe.d/blacklist-rgb-matrix.conf` with `blacklist snd_bcm2835`, then `update-initramfs -u`. | As above. The initramfs has its own copy of the blacklist. |
| Governor | `/etc/udev/rules.d/60-ondemand-governor.rules -> /dev/null` | Raspberry Pi OS sets the `ondemand` governor through this udev rule. The matrix library sets `performance` when the panel starts, which is now early in the boot; the rule could undo it seconds later. The library tries once and says nothing if it fails, so the kernel command line asks for `performance` as well; without either the kernel would use `ondemand`. |
| Wi-Fi | `/etc/NetworkManager/conf.d/wifi-powersave-off.conf` (`wifi.powersave = 2`) | A dozing radio answers a phone slowly. |
| Wi-Fi setup | `/etc/polkit-1/rules.d/10-celestial-wifi.rules` lets user `celestial` control NetworkManager: hotspot, scan, join, save and delete networks. | The app runs without privileges and does the first-time setup. |
| The Imager's Wi-Fi | Moved from `/etc/netplan` to `/etc/NetworkManager/system-connections/celestial-melody-home.nmconnection`; the country goes to `/etc/modprobe.d/celestial-wifi-country.conf`. | netplan makes its profile anew at every start, so a display that was reset would remember its giver's Wi-Fi. |
| cloud-init | `/etc/cloud/cloud-init.disabled`, once its first run has finished. | It has done its work, and it cost 7.6 seconds of every boot on this Pi. |
| Periodic jobs | Masked, see [the list](#periodic-jobs). | The device's software changes only through its own updater. Their bursts of processes and SD card access would show on the panel. |
| Journal | `/etc/systemd/journald.conf.d/90-celestial.conf`: `Storage=volatile`, `RuntimeMaxUse=16M` | No log writes to the card. Raspberry Pi OS already keeps the journal in memory; this adds the limit. |
| Watchdog | `/etc/systemd/system.conf.d/90-celestial-watchdog.conf`: `RuntimeWatchdogSec=15s` | If systemd itself hangs, the hardware resets the Pi. Raspberry Pi OS sets one minute; 15 s is the longest the Pi's watchdog counts in hardware. |
| Boot partition | `ro` added to the `/boot/firmware` line of `/etc/fstab`. | A FAT filesystem that is never written cannot be damaged by a power cut. |
| Data filesystem | A preallocated ext4 image, `/var/lib/celestial/data.img`, mounted at `/data`. See below. | Releases, the selector's state and the app's settings, separate from the system. |
| Units | Copied to `/etc/systemd/system/`; `celestial-select.service` enabled. | See [the units](#the-units). |

Originals of the three edited system files are kept once, as `/boot/firmware/config.txt.before-celestial`,
`/boot/firmware/cmdline.txt.before-celestial` and `/etc/fstab.before-celestial`.

### What was decided against

- **The matrix library's longer kernel command line** (`isolcpus=domain,managed_irq,3 nohz_full=3
  rcu_nocbs=3 irqaffinity=0,1,2`). The stock kernel configuration has `CONFIG_NO_HZ=y` only, without
  `NO_HZ_FULL` or `RCU_NOCB_CPU`, so `nohz_full=` and `rcu_nocbs=` do nothing; `survey.sh` prints the lines
  from the running kernel's own configuration to confirm that. The interrupt controller of this
  board does not honour `irqaffinity=` (`drivers/irqchip/irq-bcm2836.c`). Plain `isolcpus=3` is what remains.
- **`idle=poll`**, ever. It spins every idle core and defeats "runs cool".
- **Counting boots that end early**, to give up on a kept release that resets the whole Pi. A gift that is
  unplugged a few times in a row would lose a good release that way, and a weak supply would look the same.
  The recovery page can leave such a release by hand.
- **`MemoryMax=` on the app.** The stock command line of this Pi had `cgroup_disable=memory`, so the limit
  would silently not exist. `survey.sh` prints what this system has (`cgroup.controllers`). If `memory` is among
  them, `MemoryMax=160M` on the app and `64M` on the updater could be added; nothing measured comes near that, so
  leaving them out is fine too. Never `MemoryHigh=`: it slows the drawing down instead of ending it.

### The data filesystem

`/data` is an ext4 filesystem in one file on the root filesystem, mounted through a loop device. A file
needs no repartitioning of a card that is already running, and it can be recreated from the running system.

- The file is **preallocated** (`fallocate`): the blocks are the image's from the start, so a full root
  filesystem can never make a write to `/data` fail.
- **256 MiB is reserved for root** (`tune2fs -r 65536`). The app, as user `celestial`, is the only thing
  that can fill `/data`, and it is stopped at that line. The updater, as root, refuses to start an install
  with under 150 MB free, and a release unpacks to at most 128 MB, so there is always room for an update
  and for the selector's state file.
- The directory `/data` on the root filesystem is **immutable** (`chattr +i`). When the image is not
  mounted, a write to `/data` fails; it cannot quietly fill the root filesystem.
- The fstab line is
  `/var/lib/celestial/data.img /data ext4 loop,noatime,nofail,errors=remount-ro,x-systemd.requires=celestial-data-check.service 0 0`.
  `nofail` lets the boot go on without it. The check before the mount is `celestial-data-check.service`,
  not the sixth field: systemd checks only block devices, and for an image file it ignores both the fsck
  pass number and `x-systemd.device-timeout=` (it says so in the journal).
- In it: `/data/releases` and `/data/state` (root, 0755) and `/data/app` (`celestial`, 0750).

### Changing config.txt or cmdline.txt later

`/boot/firmware` is read-only from the first restart on. To edit a file there:

```
sudo mount -o remount,rw /boot/firmware
sudoedit /boot/firmware/config.txt
sudo mount -o remount,ro /boot/firmware
sudo reboot
```

`provision.sh` does the same by itself when it is run again. The lines between `# BEGIN celestial` and
`# END celestial` are rewritten by every run; change them in `provision.sh`, not in the file.

If the Pi does not start after provisioning, put the card in a laptop: the boot partition is the small FAT
one, and copying `config.txt.before-celestial` over `config.txt` (and the same for `cmdline.txt`) undoes
every change made there.

### Periodic jobs

Masked by `provision.sh`, each only if it is present:

| Unit | What it would do |
| --- | --- |
| `apt-daily.timer`, `apt-daily-upgrade.timer` | Download package lists and install upgrades. The kernel and everything else must stay exactly as accepted. |
| `dpkg-db-backup.timer` | Daily copy of the package database, which never changes here. |
| `man-db.timer` | Rebuilds the manual page index: a minute of CPU and card access. |
| `fstrim.timer` | Weekly discard of unused blocks on the card. |
| `e2scrub_all.timer` | Checks ext4 filesystems on LVM; there is none. |
| `logrotate.timer` | Rotates log files; the journal is in memory and nothing else logs. |
| `rpi-zram-writeback.timer` | Raspberry Pi OS writes idle compressed swap out to a file on the card, three hours after boot and then daily. |
| `cron.service` (disabled) | Every job Debian ships for it defers to a systemd timer; cron itself still starts a shell every hour. |

Left running on purpose: `systemd-tmpfiles-clean.timer` (clears old files from `/tmp` once a day; cheap,
and without it `/tmp`, which is memory, only grows).

`provision.sh` ends by printing `systemctl list-timers --all`. **Please read that list on the real Pi and
send it back**: the names above come from the packages of a plain Debian trixie container and from Raspberry
Pi OS's sources, not from the card you flashed, and any other line in the list is something that runs by
itself and should be judged.

## The units

One start of `celestial-select.service` is one **generation**: the selector chooses a release directory,
and the three programs run from that one directory until the next generation.

| Unit | What it does |
| --- | --- |
| `celestial-data-check.service` | At boot, before `/data` is mounted: `e2fsck -y` on the image, or, when an erase was asked for, a new filesystem. If it fails, the mount is not attempted. |
| `celestial-select.service` | Runs `selector select` once the attempt to mount `/data` is over, successful or not. It starts very early (no dependency on the network or on `sysinit.target`). It wants the three units below and the deadline timer, so starting it starts them. The only unit that is enabled. |
| `celestial-panel.service` | `/run/celestial/current/panel`, as root, plus the flags in `CELESTIAL_PANEL_ARGS`. Has a 15 s watchdog, fed once a second. Never killed for memory (`OOMScoreAdjust=-1000`), may lock its memory, 1 MiB stacks. Not sandboxed: the matrix library writes to `/sys` and `/proc/sys` and maps `/dev/mem`. |
| `celestial-app.service` | The release's `app`, as user `celestial`, on port 80. `Type=notify` with a 30 s watchdog. Sees the whole system read-only except its data directory. |
| `celestial-updater.service` | `/run/celestial/current/updater serve`, as root, on port 8081. A fifth of the usual weight for processor and card, so that an install does not hold up the app. |
| `celestial-fallback@.service` | Runs `selector fallback <unit>` when one of the three has hit its start limit. |
| `celestial-deadline.timer`, `.service` | 180 s after each generation starts, runs `selector deadline`. |
| `celestial-erase-data.service` | Leaves a request to erase the data filesystem and restarts the Pi. |

How they hold together:

- **A restart of the app or the updater never restarts the panel**, and the other way round. All three are
  restarted together only by a restart of `celestial-select.service`, which is how the selector switches
  releases (`systemctl reset-failed 'celestial-*'`, then `systemctl restart --no-block celestial-select.service`).
- **Start limits:** panel 10 starts in 2 minutes; app 5 in 10 minutes; updater 5 in 10 minutes. A unit that
  hits its limit triggers `celestial-fallback@`, and the selector decides: go to the release before,
  or, at the factory copy, wait 30 s and start that one unit again (the updater keeps running there, because
  installing a release is the way out). `RestartMode=direct` is what makes this fire once, at the limit,
  and not at every crash.
- **A panel that hangs** (the hardware it waits for stopped answering) is killed by its watchdog after 15 s and
  started again. If it hangs at every start this goes on for ever, on purpose: a start every 16 s stays under the
  panel's start limit, so no release is given up for a fault of the hardware. `WatchdogSec=` and the start limit
  have to be changed together. The app runs on without a panel, also when it never had one since the start: after 30
  seconds it tells systemd that it has started, so the dashboard stays up. Its health check goes on saying "not ready", so
  an update whose panel does not run is still taken back. A release whose panel does not send `WATCHDOG=1` cannot run
  with this unit.
- **If the selector itself fails**, the device still lights up. `helpers/select-generation` then points
  `/run/celestial/current` at the factory copy by its fixed path, and `helpers/unit-kept-failing` does
  the restarting itself after 30 s when `selector fallback` fails. No path ends in a unit that stays failed.
- **If `/data` cannot be used**, `helpers/start-app` gives the app `--data=/run/celestial/volatile`, a
  directory in memory, so the display runs and forgets its settings at the next restart. `/data/app` is
  used only when the selector found `/data` usable for this generation and the directory is writable.
- **A repaired filesystem that lost its directories** (which is what `e2fsck` makes of damage to the start
  of the image) gets `/data/releases`, `/data/state` and `/data/app` back at the next generation, from
  `helpers/select-generation`.
- **Erasing the storage** happens at the start of the next boot, before `/data` is mounted, when nothing
  can be using it. The request is a file (`/var/lib/celestial/erase-requested`) that is removed only after
  the new filesystem is complete, so a power cut in the middle repeats the erase.
- **The dot waits for the check.** The select unit runs after the mount of `/data`, and the mount after the
  check, so the panel stays dark while `e2fsck` or an erase runs. For a clean filesystem that is a moment;
  how long a repair or an erase of the 4 GiB image takes on the real card has not been measured.

## Wi-Fi setup

The app sets the Wi-Fi up, through NetworkManager's `nmcli`. Nobody needs a computer for it:

1. A display without a saved network starts a hotspot of its own and shows two ways to join it, in turns: a QR code
   for a phone's camera, for 20 seconds, and the password in letters, for 45. The second is for a phone that cannot
   join from a code: choose `celestial-melody-setup`, whose name stands above the letters, in its Wi-Fi list and type the
   16 capitals, without spaces. Once a
   phone has joined, a QR code with the address of the setup page comes first, for 20 seconds, and the other two take
   turns with it. The address, `10.42.0.1`, also stands under the letters. On that page the person enters the home
   Wi-Fi's name and password and a new 4-digit PIN.
2. The display says "JOINING YOUR WI-FI" while it joins that network, and then shows another QR code, with its new
   address. It stays until the dashboard has been opened once.
3. If the details were wrong, a red dot flashes, the display says "COULD NOT JOIN YOUR WI-FI" until the hotspot is back,
   and then shows the ways to join it again.

A display provisioned with the Imager's Wi-Fi skips the first step, and has no PIN until one is set in Settings.

| What happens | What the display does |
| --- | --- |
| The saved network is missing at power on | Waits five minutes, then starts the hotspot. The usual pictures carry on, and the code and the letters come between them, together for 65 seconds, about every six minutes. They stay up while a phone has the setup page open, and in the first 35 minutes after power on also once a phone has only joined the hotspot: later that says little, because a phone that has been on the hotspot before joins it by itself. About every five minutes the display tries the saved network again, or after 15 while a phone keeps the codes up. |
| The same, on a display that is off, by hand or by the schedule | It lights up for the codes only during the first 30 minutes after power on, and then stays dark. Unplugging it and plugging it back in brings them back. A phone that has the setup page open when the 30 minutes are over keeps them until five minutes after it was last heard from. One that has only joined keeps them until 35 minutes after power on at the latest. A restart of the app alone does not count as power on. Without the internet a display that has just been powered on does not know the time, so it cannot follow the schedule and is on until it does; one that was switched off by hand is off all the same. |
| A display that has never been set up, or was reset, is off by an old setting | Shows its codes all the time, until the dashboard has been opened. |
| The Wi-Fi drops while it is running | The display carries on, and NetworkManager joins again by itself. It stops trying once a router has refused the password, so after ten minutes the app asks for the saved network too, and again every five. There is no hotspot until the next power on. |
| The PIN is forgotten | Switch the router off, unplug the display and plug it back in, wait about five minutes for the code or the letters and set it up again with a new PIN, with the router back on by the time the Wi-Fi details are sent. Until then the phone has to stay awake with the setup page open: when it has been silent for five minutes the display tries the saved network, and is back on it with the old PIN. A display that is off shows them too, for the first half hour. The dashboard's PIN page says all this as well. Nothing else is lost. |
| Somebody guesses at the PIN | After five wrong ones an address waits a minute, after five more ten minutes, then an hour each time. All addresses together get 15 wrong ones, and one more every two minutes; until then every phone that has yet to enter the PIN waits too. The journal names the address, never the PIN. |
| "Reset this display" in Settings, under "About this display" | Forgets the Wi-Fi, Spotify, the PIN and the dates of the birthday and the anniversary, ends a test pattern, and starts setup again, with a new password for the hotspot. The photos and the other settings stay, the place for the weather among them: delete the photos first for a display that goes to somebody else. |

The hotspot is called `celestial-melody-setup`, or what `HOTSPOT_SSID` in `device.env` says. Its password is random,
made by each display when it first needs one and again after a reset, and kept in `/data/app/hotspot-password`. It has
16 letters, each one of 13 that are hard to confuse on the panel, which is 59.2 bits. It is shown only on the panel,
as a QR code and in letters, which a test pattern does not cover during setup, so whoever is on the hotspot has stood
in front of the display since its last reset. That is why setting it up there
replaces a forgotten PIN without asking for it; the new PIN and the new network take the place of the old ones only
once the network has been joined. Until setup is done the dashboard shows and changes nothing else.

**Before giving the display away:** the Imager's `network-config` file on the boot partition may still hold your
Wi-Fi password in plain text after a reset. Look for it before the display leaves the house.

## Where everything lives

```
/usr/local/lib/celestial/selector            the selector (frozen)
/usr/local/lib/celestial/select-generation   helpers (frozen): one generation's choice, with the fixed-path fallback
/usr/local/lib/celestial/start-app             chooses the app's data directory
/usr/local/lib/celestial/unit-kept-failing     runs `selector fallback`, with its backstop
/usr/local/lib/celestial/check-data            the check, or the erase, before /data is mounted
/usr/local/lib/celestial/format-data           makes the image file anew, with an empty filesystem
/usr/local/lib/celestial/factory/            the factory copy of the release
/etc/celestial/device.env                    settings fixed at provisioning (root, 0600)
/etc/systemd/system/celestial-*              the units
/var/lib/celestial/data.img                  the data filesystem, as one preallocated file
/var/lib/celestial/data.size                 how large that file is to be, for when an erase makes it anew
/var/lib/celestial/erase-requested           present only between an erase request and the next boot
/data/releases/  /data/state/                releases installed by the updater; the selector's state
/data/app/                                   the app's: settings, photos, PIN, Spotify login, last forecast
/run/celestial/current                       symlink to the release directory of this generation
/run/celestial/select.json                   what the selector decided for this generation
/run/celestial/panel.sock                    the panel's socket
/run/celestial/volatile/                     the app's data directory when /data cannot be used
/var/lib/systemd/pstore/                     what the kernel said before the last reset, if anything
~/celestial-install/                         what install-release.sh copied (not needed to run)
```

`/etc/celestial/device.env` keys, all optional: `CELESTIAL_UPDATE_IMAGE`, `CELESTIAL_UPDATE_CHANNEL`,
`CELESTIAL_REGISTRY_URL`, `CELESTIAL_PANEL_ARGS`, `HOTSPOT_SSID`, `SPOTIFY_CLIENT_ID`,
`SPOTIFY_CLIENT_SECRET`, `SPOTIFY_REDIRECT_URI`. After changing `CELESTIAL_PANEL_ARGS`:
`sudo systemctl restart celestial-panel.service`; after `HOTSPOT_SSID` or a `SPOTIFY_` key:
`sudo systemctl restart celestial-app.service`. A `device.env` that exists is never rewritten, so on a Pi that was
provisioned before a key existed it has to be added by hand. What Spotify needs is in the
[main README](../README.md#spotify).

## Replacing the factory copy

```
device/install-release.sh factory <release directory>
```

copies the release and runs `sudo provision.sh --factory-only`: the release is verified, swapped into
`/usr/local/lib/celestial/factory`, and the display restarts from it at once (through the selector's
`/run/celestial/force-factory` marker). The selector, the units and the system settings are not touched.
Until the Pi is next restarted, or an update is installed, it runs the factory copy even if a release installed
by the updater is the current one. Releases do not otherwise arrive this way: the updater installs only what the
registry serves.

## Going back to v0.2.3

v0.2.3 is the last release of the first build (TypeScript in Docker, updated by Watchtower). It lives on the
`v0.2.3` tag, which is where `main` stood until this build was merged into it, and its image is
`ghcr.io/lahlan-h/celestial-melody:latest` (also `:v0.2.3`). Nothing in this build touches the tag or the
images: the release workflow here publishes only `:v<version>` and `:stable`. The two builds share nothing on the Pi either. This build runs no Docker, and
`provision.sh` is written for a freshly flashed card, not for a card that runs v0.2.3.

So the way back is the SD card, and there are two routes.

### Route 1: keep the v0.2.3 card (two minutes)

Set this build up on a **second SD card**, and leave the card that runs v0.2.3 exactly as it is: do not
run `install-release.sh` or `provision.sh` against the Pi while that card is in it. Label the two cards. If
the wrong card is in, both scripts stop with "This card is set up for v0.2.3" and leave it as it was. They
know it by the boot dot's unit (the boot light's, before v0.1.2) and by the Docker volume with the PIN and
the Spotify login.

To go back: unplug the display, swap the cards, plug it in. v0.2.3 starts as it was, with its Wi-Fi, PIN
and Spotify login, because all of them are on that card. On the laptop, forget the other card's SSH
identity before connecting:

```
ssh-keygen -R celestial.local
```

Two things to expect:

- Linking Spotify on this build may log the v0.2.3 card out (both use the same Spotify app). v0.2.3 then
  shows its QR code for linking again, which takes a minute.
- Both cards answer as `celestial.local`, and the router may give them different addresses.

### Route 2: rebuild v0.2.3 on a card (about half an hour)

For when the v0.2.3 card is gone or has been overwritten. It needs the `.env` file v0.2.3 was set up with
(`packages/core/.env` in the folder where v0.2.3 was built: the Spotify client id and secret, the redirect
address and the hotspot's name and password), so keep that file. Git ignores it, so it stays in that folder
when `main` moves on to this build.

1. Flash the card with Raspberry Pi Imager as for this build (Raspberry Pi OS Lite 64-bit, hostname
   `celestial`, user `pi`, your Wi-Fi, SSH with your key), start the Pi and wait a few minutes.
2. In a checkout of the `v0.2.3` tag (`git worktree add ../celestial-melody-v0.2.3 v0.2.3`), with `.env`
   copied into its `packages/core/` and `PORT=80` in it:

   ```
   ssh-keygen -R celestial.local
   ssh pi@celestial.local mkdir -p celestial-melody
   scp -r compose.yaml pi packages/core/.env pi@celestial.local:celestial-melody/
   ssh -t pi@celestial.local "sudo celestial-melody/pi/setup.sh && sudo reboot"
   ```

   `pi/setup.sh` installs Docker and starts `ghcr.io/lahlan-h/celestial-melody:latest`, which is v0.2.3 for
   as long as nobody pushes another tag on the old build.
3. The display shows its QR code for linking Spotify. The PIN is gone with the old card: Wi-Fi came from the
   Imager, so v0.2.3 asks for none.

To be certain of getting v0.2.3 itself whatever `latest` names by then, change the image line of
`compose.yaml` on the Pi to `ghcr.io/lahlan-h/celestial-melody:v0.2.3` before step 2's `setup.sh`.

### Setting up over a v0.2.3 card

Only when there is no second card, and going back by Route 2 is good enough. `--over-v0.2.3` makes both
scripts go ahead; `--force` does not. The flag only lifts the refusal: it does not remove or stop v0.2.3,
whose container would go on using the panel and port 80 beside this build. So stop it for good first:

```
ssh -t pi@celestial.local sudo systemctl disable --now docker.service docker.socket containerd.service celestial-melody-boot-dot.service
device/install-release.sh provision build/release build/selector --over-v0.2.3
```

v0.2.3's files stay on the card, so every later `install-release.sh` or `provision.sh` on it needs the flag
too. This way has never been tried on a Pi; a freshly flashed card is the one this folder is written for.

### What keeps the way back open

- Never push another `v0.2.x`-style tag on a commit of the old build unless you mean to release it: the
  workflow at that commit moves `latest`. A tag on this build runs this build's workflow, which does not.
- Do not delete the `v0.2.3` image or the `latest` tag from the package's page on GitHub.
- Keep `packages/core/.env` from the folder where v0.2.3 was built. This build takes the same Spotify values
  and hotspot name in `/etc/celestial/device.env`; it makes the hotspot's password itself.

## When something is wrong

In order of how much is lost:

1. **The recovery page, `http://celestial.local:8081/`.** Served by the updater, so it works when the app
   is dead. It shows the versions and the last result and offers: check, install, revert, and, only when
   the storage could not be opened at the last start, erase storage. While the app answers and a PIN is set, a phone
   has to have entered the PIN on the dashboard first; the page says so and links there. On the setup hotspot, where
   the dashboard takes no PIN, it is open at `http://10.42.0.1:8081/`. When the app does not answer the page is open to
   everybody on the network, because it is then the only way in.
2. **Look.** `systemctl status 'celestial-*'`, `journalctl -b -u 'celestial-*'`,
   `cat /run/celestial/select.json`, `sudo /usr/local/lib/celestial/selector status`,
   `ls /var/lib/systemd/pstore/`. The journal is in memory: it starts empty at every boot.
3. **Run the factory copy until the next restart:**
   `sudo touch /run/celestial/force-factory && sudo systemctl restart celestial-select.service`
4. **Erase the storage by hand:** `sudo systemctl start celestial-erase-data.service`. The Pi restarts,
   makes a new, empty data filesystem and runs the factory copy. Installed releases, the photos and the app's
   settings are lost; the system, the factory copy and `device.env` are not.
5. **Reflash.** Nothing on the card is needed to make a new one: write the card, first boot, provision,
   as above. Everything in `/data` is lost.

A data filesystem that is damaged is repaired at boot where `e2fsck` can. Where it cannot, `/data` stays
unmounted, the factory copy runs with settings kept in memory, and the recovery page offers the erase.

An error while the display runs only makes `/data` read-only, with everything still on it. **Unplugging the display
and plugging it in again repairs that.** The recovery page and the dashboard say so, and the erase is refused.

**Never run `e2fsck -y` on `/var/lib/celestial/data.img` by hand.** Given the file itself, `e2fsck` can
write far beyond the end of a damaged filesystem, and the file grows: in the container a 1 GiB image came
out as a sparse file of 13 TB. `helpers/check-data` goes through a loop device for that reason. Looking is
safe: `sudo e2fsck -fn /var/lib/celestial/data.img` with `/data` unmounted changes nothing.

## What has and has not been checked

Checked, by `device/test/run.sh` (Docker on the laptop; Debian trixie, systemd 257.13, e2fsprogs 1.47.2,
util-linux 2.41.5, the versions of Raspberry Pi OS trixie):

- Every script parses (`bash -n`, `sh -n`) and passes shellcheck 0.10.0; every unit passes
  `systemd-analyze verify`.
- `provision.sh` and `install-release.sh` refusing a card with each trace of v0.2.3, and going past the
  refusal with `--over-v0.2.3`. The traces are empty stand-ins, and `ssh` and `sudo` are too.
- In a container whose first process is systemd, with stand-ins for the selector, the panel, the app and
  the updater: `provision.sh` on a copy of the stock `config.txt`, `cmdline.txt` and `fstab`, run twice,
  with the second run changing nothing; the boot; a restart of the app leaving the panel alone; a new
  generation; the start limit and the fallback; a failing `selector select`; a failing
  `selector fallback`; the app's watchdog and the panel's; a panel that is dead from the start; the deadline timer;
  a boot without `/data`; a damaged data
  filesystem repaired at boot; one repaired into an empty filesystem, with its directories put back; a
  destroyed one leaving `/data` unmounted; the erase; the acceptance scripts against a canned
  `/api/status`.
- `install-release.sh` on macOS (bash 3.2, bsdtar) with stand-ins for `ssh` and `sudo`, and its tar stream
  unpacked by GNU tar.

**Never run on a real Pi, which is everything that matters about it:**

- `provision.sh` as a whole on Raspberry Pi OS: the real `config.txt`, `cmdline.txt` and `fstab` of the
  card you flash, the real `update-initramfs`, NetworkManager, cloud-init and the real list of timers.
- That the Pi **starts** with `gpu_mem=16` and without `vc4-kms-v3d`, and that `vcgencmd` and the throttle
  flags still work then. No source was found that tests exactly this board with this system; the evidence
  is indirect (the overlay only loads the graphics driver; the documentation describes `gpu_mem=16` and the
  cut-down firmware). If it does not start, see "Changing config.txt" above.
- `isolcpus=3` and `cpufreq.default_governor=performance` taking effect, and the governor staying at `performance`
  with the udev rule masked.
- The `ramoops` overlay: that a crash log survives a watchdog reset and appears in
  `/var/lib/systemd/pstore/`.
- `RuntimeWatchdogSec=15s` with the Pi's watchdog hardware, and that the Pi resets when systemd hangs.
- The boot order with the real card: how long after power the dot appears, and that the selector always
  runs after the mount of `/data` has finished.
- Wi-Fi setup on the Pi's own radio: the hotspot, a phone joining it and scanning the codes, and the move of the
  Imager's Wi-Fi.
- The units with the real `selector`, `panel`, `app` and `updater`. The container used stand-ins: nothing
  here has driven the LED matrix, the panel socket, or the real selector's state.
- The loop-mounted image on the real card: its speed, and its behaviour over power cuts.
- Wi-Fi power saving off and Bluetooth off on this board with this system.
- `install-release.sh` over a real SSH connection with a key that needs a touch.
- `acceptance/loads.sh wifi` and `sd`, `acceptance/blind.sh loads`, and the other acceptance scripts (`survey.sh`,
  `look.sh`, `faults.sh`, `boots.sh`, `wifi.sh`, `cycle.sh`, `soak.sh`, `soaks.sh`) on the Pi's own `/proc` and `/sys` and with
  the real panel, and every number in `acceptance/README.md`.
- How long the check, a repair and an erase of the 4 GiB image take on the card, during which the panel
  is dark.

## Things that look odd and are deliberate

- **`RestartMode=direct`** on the three release units. With systemd 257, `OnFailure=` of a `Restart=always`
  unit otherwise runs after *every* failed run, not only at the start limit (measured).
- **`unit-kept-failing` looks for a queued job** before it asks the selector to fall back. systemd also runs
  `OnFailure=` for a unit that fails while being stopped, and gives the same result code for both, so without
  this a new release could be blamed for how the old one stopped (measured). It asks for the unit's state and
  its job in one call: between two calls a restart can finish, and a healthy release would be blamed.
- **The erase happens at the next boot**, not when it is asked for: a mounted filesystem cannot be recreated
  safely while programs still hold it.
- **Only `celestial-select.service` is enabled**; it wants the other three. With `PartOf=` alone, a unit that
  had hit its start limit was not started again by the next generation.

## Sources

- Raspberry Pi firmware, `boot/overlays/README` (github.com/raspberrypi/firmware): the `ramoops` and
  `disable-bt` overlays, `dtparam=audio`, `dtparam=watchdog`; "With systemd-pstore enabled (as it is on
  Raspberry Pi OS) the crash logs are moved to /var/lib/systemd/pstore/ on reboot".
- Raspberry Pi Linux, branch `rpi-6.18.y` (github.com/raspberrypi/linux):
  `arch/arm/boot/dts/overlays/ramoops-overlay.dts`; `arch/arm64/configs/bcm2711_defconfig` (`NO_HZ`,
  `PREEMPT`, `PSTORE_RAM`, `BLK_DEV_LOOP`); `drivers/watchdog/bcm2835_wdt.c` (the 20-bit counter, about
  16 seconds).
- Raspberry Pi documentation, `config.txt` memory options (github.com/raspberrypi/documentation):
  `gpu_mem`, its minimum of 16 and the cut-down firmware; `auto_initramfs`.
- `raspberrypi-sys-mods`, branch `pios/trixie` (github.com/RPi-Distro/raspberrypi-sys-mods): the watchdog
  and journal drop-ins Raspberry Pi OS ships, and `60-ondemand-governor.rules`.
- `rpi-swap` (github.com/raspberrypi/rpi-swap): zram swap and the writeback timer.
- "Cloud-init on Raspberry Pi OS" (raspberrypi.com/news/cloud-init-on-raspberry-pi-os): what the Imager
  writes and where the network settings go.
- hzeller/rpi-rgb-led-matrix, README and `lib/gpio.cc` (github.com/hzeller/rpi-rgb-led-matrix): sound off,
  the `snd_bcm2835` blacklist, the CPU isolation advice, what the library writes in `/sys` and `/proc/sys`.
- The manual pages of systemd 257: `systemd.unit(5)`, `systemd.service(5)` (`RestartMode=`),
  `systemd.mount(5)` (`x-systemd.requires=`, `nofail`), `systemd.exec(5)`, `systemd.timer(5)`.
- This project's own survey of the old Pi (the stock `config.txt` and command line, `cgroup_disable=memory`,
  the 7.6 s cloud-init, the watchdog's 15 s).
