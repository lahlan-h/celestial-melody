# celestial-melody

A 64x64 LED display that runs by itself: a Raspberry Pi Zero 2 W driving an Adafruit LED matrix panel
(ada5407) through an Adafruit RGB Matrix Bonnet (ada3211).

**Status: foundations only.** Drawing, unattended operation and updates are built and tested on a laptop.
Nothing has run on the Pi yet. The features (photo albums, weather, clock and quote, Spotify, the dashboard)
come after the [hardware acceptance run](device/acceptance/README.md) has passed. What the app shows until
then are test patterns, and the page it serves is a test console.

## How it works

Four programs, started by systemd. No container runs on the Pi.

| Program | What it does |
| --- | --- |
| [`panel`](panel/README.md) (C++) | Owns the LED matrix. After every fifth refresh it asks the app for the next frame. |
| `app` (Go) | Draws the frames, and serves the web page on port 80. |
| `updater` (Go) | Installs a new release when asked to, and keeps it only if it proves healthy. Serves a recovery page on port 8081 that works when the app does not. |
| `selector` (Go) | Decides at every start which release runs, and goes back to the last good one. Installed once and never updated. |

`app`, `panel` and `updater` are always released together as one directory.

**Why the picture holds still.** The panel sets the pace, not a timer in the app. A frame that comes late
leaves the last one standing for another thirtieth of a second, and animations advance by frames shown, so a
stall is a short pause and never a jump. The thread that refreshes the panel sleeps between refreshes and its
memory cannot be swapped out. [panel/PROTOCOL.md](panel/PROTOCOL.md) has the details.

**How an update works.** Nothing updates by itself. The web page asks the registry what the `stable` tag
names, and installs exactly that when told to:

1. The updater downloads the release by its SHA-256 digest into a staging directory, checks every file,
   starts each new program once, and has the new updater prove that it can reach the registry itself.
2. The selector records the release as pending, and everything restarts from it.
3. The new updater watches the app for a minute: the page answers, the panel is being fed, something is lit.
   Then the release is kept. If not, or if it says nothing for three minutes, or if it crashes over and over,
   the previous release comes back and the page says why.

"Go back" on the page does the same by hand: to the release before, or to the factory copy when there is none.

Up to step 2 the running release is untouched, so a power cut or a lost connection costs nothing. After it, a
pending release has two starts to prove itself. Below the two installed releases there is always the factory
copy, on the part of the card that updates never write to.

## Working on it

Docker is all that has to be installed; Go and the C++ compiler run in containers.

```bash
make dev
```

starts the app without a panel at <http://localhost:8080>, where the preview shows the very frames the panel
would get. The preview is for content: it cannot show flicker, brightness or smoothness, which belong to the
real panel.

| Command | What it does |
| --- | --- |
| `make test` | Vets the code and runs the quick tests. |
| `make test-panel` | Builds the real panel program and runs the app's side of the protocol against it, without hardware. |
| `make test-update` | Installs good and bad releases on a simulated device: a bad image, a failed health check, a lost connection, a power cut. About three minutes. |
| `make image` | Builds the release image. `docker run -p 8080:8080` on it is a preview. |
| `make release-dir` | Puts a release and the selector in `build/`, for setting up a Pi. |
| `device/test/run.sh` | Sets up a container as if it were the Pi and drives the systemd units through their failures. About fifteen minutes. |

`dev/go` is the Go command, for example `dev/go test ./internal/scene/`.

### Adding a display mode

A mode is a `Scene` (`internal/scene/scene.go`): one method that paints a frame.

1. Write a type with `Draw(f *frame.Frame, in *Inputs)`. Move things by `in.Tick`, take the time from
   `in.Now`, and allocate nothing.
2. Add one line to the `scenes` table in the same file. It is then in the settings and on the page.
3. Add it to the golden frames in `scene_test.go`, and make them with
   `dev/go test ./internal/scene/ -update`. Look at the PNGs in `internal/scene/testdata` before keeping them.

### Where things are

```
panel/      the panel program, and the protocol it speaks
cmd/        app, updater, selector: flags and start-up only
internal/   what they are made of
  frame, font, scene      pictures
  panelclient, preview    getting frames to the panel and to the web page
  app                     the render loop, the web page and its API
  thermal, device         keeping cool, and reading the Pi's own numbers
  settings, atomicfile    keeping things on the card
  registry, updater       installing a release
  release                 the selector's decisions
  bundle                  what a release directory holds
device/     setting up a Pi, the systemd units, the hardware acceptance run
test/       tests that need more than one of the programs
```

## Releasing

Put the new version in `VERSION`, commit, tag it with the same number and push both:

```bash
git tag --annotate --message "release v$(cat VERSION)" "v$(cat VERSION)"
```

```bash
git push --follow-tags
```

GitHub Actions runs every test, publishes `ghcr.io/lahlan-h/celestial-melody:v<version>`, starts the image it
just published, checks that a device would accept it, and only then moves the `stable` tag that devices
follow. The package has to be public: a device downloads it without an account.

To withdraw a release, move `stable` back to an earlier version. Devices then offer that one:

```bash
docker buildx imagetools create --prefer-index=false --tag ghcr.io/lahlan-h/celestial-melody:stable ghcr.io/lahlan-h/celestial-melody:v0.3.0
```

## Setting up a Pi

[device/README.md](device/README.md) goes from a blank SD card to a running device, and says where everything
is kept and what to do when something is wrong.

## Licence

`panel` links [rpi-rgb-led-matrix](https://github.com/hzeller/rpi-rgb-led-matrix) and is distributed under the
GNU GPL, version 2 or later ([panel/COPYING](panel/COPYING)). The other programs talk to it only through a
socket.
