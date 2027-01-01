<h1 align="center">celestial-melody</h1>

<p align="center">
  A wall-mounted 64×64 LED display for the planets, the weather, a living forest, a garden that grows<br>
  with the books you read, your photos and whatever is playing on Spotify.
</p>

<p align="center">
  <a href="https://github.com/lahlan-h/celestial-melody/actions/workflows/release.yml"><img src="https://img.shields.io/github/actions/workflow/status/lahlan-h/celestial-melody/release.yml?branch=main&label=tests" alt="tests"></a>
  <a href="CHANGELOG.md"><img src="https://img.shields.io/github/v/tag/lahlan-h/celestial-melody?label=release&sort=semver&color=abd7e5" alt="latest release"></a>
  <img src="https://img.shields.io/badge/raspberry%20pi-zero%202%20w-C51A4A?logo=raspberrypi&logoColor=white" alt="Raspberry Pi Zero 2 W">
  <img src="https://img.shields.io/badge/spotify-integration-1DB954?logo=spotify&logoColor=white" alt="Spotify integration">
</p>

<p align="center">
  <img src="celestial-melody-icon.png" alt="A ringed planet among stars" width="400">
</p>

## What it shows

<div align="center">

| Planets | Weather | Forest | Garden | Photos | Music |
| :---: | :---: | :---: | :---: | :---: | :---: |
| <img src=".github/readme/planets.png" alt="The solar system with the date, temperature and time" width="160"> | <img src=".github/readme/weather.png" alt="Australia from space under a fair sky" width="160"> | <img src=".github/readme/forest.png" alt="A misty green forest with the time over it" width="160"> | <img src=".github/readme/garden.png" alt="A garden of pale flowers round a pond at night, under the moon and three figures of stars" width="160"> | <img src=".github/readme/photos.png" alt="A photo of a sunset with the time and weather on top" width="160"> | <img src=".github/readme/music.png" alt="A turning record wearing an album cover" width="160"> |

</div>

- **Planets.** The solar system as it stands today, with the time and a widget in each corner. Or, in its place,
  the Milky Way from above, turning slowly.
- **Weather.** The weather over Australia, seen from space.
- **Forest.** An enchanted forest that never stands still, with a clock over it or without one.
- **Garden.** A garden at night, under the moon as it is tonight. Every book finished this year opens a flower and
  lights a star, and at twice the year's target all of it is in flower. The books are looked up in Open Library or
  typed in.
- **Photos.** Albums added from a phone, shown as a slideshow.
- **Music.** What is playing on Spotify, as a turning record.
- **A schedule.** A different screen, or none, at set times of day, each at its own brightness.
- **Special days.** Short pieces for a birthday, an anniversary, 14 February and the end of the year, with snow on
  Christmas Day and confetti on the birthday.

Everything is chosen on a dashboard that the display serves itself at `http://celestial.local`, from a phone on
the same Wi-Fi and behind a 4-digit PIN. First-time setup is a QR code on the panel. Without the internet the
display carries on with what it has. The [changelog](CHANGELOG.md) says what each release brought.

## Hardware

| Part | What it is for |
| --- | --- |
| Raspberry Pi Zero 2 W | Runs everything. |
| Adafruit 64×64 RGB LED matrix (product 5407) | The panel. |
| Adafruit RGB Matrix Bonnet (product 3211) | Joins the two, with GPIO 4 and GPIO 18 soldered together ([why](panel/README.md#how-the-settings-were-chosen)). |

One display has been built and set up from a phone. The [hardware acceptance run](device/acceptance/README.md)
has passed stages 0 and 1; the later stages are still owed.

## How it works

Four programs, started by systemd. No container runs on the Pi.

| Program | What it does |
| --- | --- |
| [`panel`](panel/README.md) (C++) | Owns the LED matrix and asks the app for a frame 30 times a second. |
| `app` (Go) | Draws the frames, gets the weather and the music, and serves the dashboard. |
| `updater` (Go) | Installs a new release when asked to, and keeps it only if it proves healthy. |
| `selector` (Go) | Decides at every start which release runs, and goes back to the last good one. |

The panel sets the pace, so a late frame is a short pause and never a jump ([the protocol](panel/PROTOCOL.md)).
Nothing updates by itself: the dashboard offers a release, and one that does not prove healthy is rolled back.

## Build one

1. [Set up a Pi](device/README.md#from-a-blank-sd-card) from a blank SD card.
2. [Check it on the hardware](device/acceptance/README.md).
3. If it is for someone else, [prepare it for its owner](device/README.md#preparing-a-display-for-its-owner):
   nobody can log in to it once it has left.

### Spotify

Music needs a Spotify app of your own, made at [developer.spotify.com](https://developer.spotify.com). Its details
go in `device.env` ([the keys](device/README.md#where-everything-lives)), and its redirect address is the page in
`docs/spotify-callback`, published over HTTPS. Then link an account in Settings.

- The owner of the app needs **Spotify Premium**.
- Besides the owner, at most **five accounts** can use it, each added under "User Management" of the app first.
- **The link lasts six months.** Spotify then ends it, and it has to be made again in Settings.

## Development

Docker is all that has to be installed; Go, Node and the C++ compiler run in containers.

```bash
make dev
```

This builds the dashboard and starts the app without a panel at <http://localhost:8080>. Home shows the very
frames the panel would get, and the "Preview" sheet in Settings has switches for what only the device can do. It
cannot show flicker, brightness or smoothness, which belong to the real panel.

```bash
make mimic
```

The same preview with the device in the terminal: the picture the panel would show, and beside it the Wi-Fi
network and the rest of what the device says about itself. Keys turn the switches, and a phone on the same Wi-Fi
can open the dashboard at the address the screen gives: [quick start and operation guide](cmd/mimic/README.md).

| Command | What it does |
| --- | --- |
| `make test` | Checks the dashboard, vets the Go code and runs the quick tests. |
| `make test-panel` | Runs the app's side of the protocol against the real panel program, without hardware. |
| `make test-update` | Installs good and bad releases on a simulated device. |
| `make release-dir` | Puts a release and the selector in `build/`, for setting up a Pi. |
| `device/test/run.sh` | Drives the systemd units through their failures in a container. About fifteen minutes. |
| `dev/go` | The Go command, for example `dev/go test ./internal/scene/`. |
| `dev/release-notes` | Checks the entry of a version in the changelog and prints it as a release carries it. |

```
panel/      the panel program and the protocol it speaks
cmd/        app, updater, selector, mimic: flags and start-up only
internal/   what they are made of
web/        the dashboard (React), with a simulated display to work against
device/     setting up a Pi, the systemd units, the hardware acceptance run
docs/       the page Spotify's login comes back through
test/       tests that need more than one of the programs
```

## Releasing

Put the new version in `VERSION`, say what it brings in `CHANGELOG.md`, commit, tag it with the same number and
push both. Displays show that entry to their owners word for word; the changelog says how it has to look.

```bash
git tag --annotate --message "release v$(cat VERSION)" "v$(cat VERSION)"
```

```bash
git push --follow-tags
```

GitHub Actions runs every test, publishes `ghcr.io/lahlan-h/celestial-melody:v<version>`, checks that a device
would accept it, and only then moves the `stable` tag that devices follow. The package has to be public: a device
downloads it without an account. A tag with anything after the number, such as `v0.5.0-rc1`, never becomes
`stable`.

To withdraw a release, move `stable` back to an earlier version, 0.4.0 or later. Devices then offer that one and
refuse to install the withdrawn one.

```bash
docker buildx imagetools create --prefer-index=false --tag ghcr.io/lahlan-h/celestial-melody:stable ghcr.io/lahlan-h/celestial-melody:v<earlier version>
```

## Licence

`panel` links [rpi-rgb-led-matrix](https://github.com/hzeller/rpi-rgb-led-matrix) and is distributed under the
GNU GPL, version 2 or later ([panel/COPYING](panel/COPYING)). The other programs talk to it only through a
socket.
