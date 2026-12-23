# celestial-melody

A 64x64 LED display that runs by itself: a Raspberry Pi Zero 2 W driving an Adafruit LED matrix panel
(ada5407) through an Adafruit RGB Matrix Bonnet (ada3211).

**Status: runs on the Pi.** One device has been set up from a blank card, has shown its test pictures and has been
set up from a phone: stages 0 and 1 of the [hardware acceptance run](device/acceptance/README.md). The later stages
are still owed.

## What it does

- **Planets.** The solar system as it stands today, with the time under it and a small widget in each corner: the
  date, the temperature, the weather, the high and low, sunrise, sunset, the moon, or nothing. From 30 November to
  24 December one corner can count the days until Christmas instead, and does so again the next year.
- **Weather.** The weather over Australia, seen from space. It comes from [Open-Meteo](https://open-meteo.com) and
  needs no account. The clock follows the place chosen for it. Looking through the coming hours and days on the
  dashboard shows each of them on the panel, marked `+2H` or `+1D`, for as long as somebody is looking.
- **Photos.** Albums, added from a phone and shown as a slideshow, with the time and weather on top if wanted, and
  if wanted with Planets and Weather after every few photos.
- **Music.** What is on Spotify, as a turning record. By default music takes over whatever else is showing.
- **A schedule.** Another of these, or nothing at all, at set times of day.
- **Choices by hand.** Tapping a screen on the dashboard shows it at once, whatever the schedule says, and switches
  the display on if it was off. That and the on/off switch hold until the schedule's next change; without a schedule
  they hold for good. A restart also gives the display back to the schedule, unless it was switched off by hand.
- **Special days.** Four short pieces that take the display over and give it back: the planets wound back to the
  day of birth on a birthday, the sky of that night on an anniversary, a heart in the summer sky on 14 February,
  and an hourglass for the last ten seconds of the year. They play at 8:00 and 20:00 (the anniversary at midnight
  too); one that falls while the display is dark plays when it is next lit that day, except the end of the year.
  Once begun, the end of the year plays out even if the schedule switches the display off at midnight.
  The two dates are kept on the device and nowhere else, and "Reset this display" forgets them. The two sky pieces
  need a place for the weather, in the southern hemisphere.
- **Christmas Day and the birthday.** From midnight to midnight snow falls over whatever the display shows on
  25 December, with lights along the edges, and confetti on the birthday, with bunting and streamers. The lights
  and the bunting go only where the picture is dark, so they cover nothing, and a photo that fills the panel gets
  the snow or the confetti alone. Each has its own switch under "Special days". A birthday on 29 February is kept
  on the 28th in other years, and one on 25 December is a birthday.

Everything is chosen on a dashboard that the display serves itself, at `http://celestial.local`: from a phone on
the same Wi-Fi, behind a 4-digit PIN. The first time, the display opens a hotspot and shows a QR code to join it,
with the password in letters for a phone that can't, then a code for its setup page
([how that goes](device/README.md#wi-fi-setup)). Without the internet it carries on with what it has.

### Spotify

Spotify needs an app of its own, made at [developer.spotify.com](https://developer.spotify.com), whose details go
in `device.env` ([the keys](device/README.md#where-everything-lives)). Its redirect address is the page in
`docs/spotify-callback`, published over HTTPS. Then link an account in Settings.

- **The link lasts six months.** Spotify then ends it, however it is used, and it has to be made again in Settings.
  The dashboard says so when it has happened; the display itself does not.
- The owner of the app needs **Spotify Premium**.
- Besides the owner, at most **five accounts** can use it, each added under "User Management" of the app first.

## How it works

Four programs, started by systemd. No container runs on the Pi.

| Program | What it does |
| --- | --- |
| [`panel`](panel/README.md) (C++) | Owns the LED matrix. After every fifth refresh it asks the app for the next frame. |
| `app` (Go) | Draws the frames, gets the weather and the music, and serves the dashboard on port 80. |
| `updater` (Go) | Installs a new release when asked to, and keeps it only if it proves healthy. Serves a recovery page on port 8081 that works when the app does not; while the app runs, its buttons need the PIN too, except over the setup hotspot. |
| `selector` (Go) | Decides at every start which release runs, and goes back to the last good one. Installed once and never updated. |

`app`, `panel` and `updater` are always released together as one directory.

**Why the picture holds still.** The panel sets the pace, not a timer in the app. A frame that comes late
leaves the last one standing for another thirtieth of a second, and animations advance by frames shown, so a
stall is a short pause and never a jump. The thread that refreshes the panel sleeps between refreshes and its
memory cannot be swapped out. [panel/PROTOCOL.md](panel/PROTOCOL.md) has the details.

**How an update works.** Nothing updates by itself. The dashboard asks the registry what the `stable` tag
names, and installs exactly that when told to. If `stable` has moved since, it says so instead, and shows what is on
offer now:

1. The updater downloads the release by its SHA-256 digest into a staging directory, checks every file,
   starts each new program once, and has the new updater prove that it can reach the registry itself.
2. The selector records the release as pending, and everything restarts from it.
3. The new updater watches the app for a minute: the page answers, something is lit, and at least 95% of that
   minute's frames came in time. Then the release is kept. If not, or if it says nothing for three minutes, or if
   it crashes over and over, the previous release comes back and the page says why. It does the same for a release
   that starts to crash long after it was kept.

A display that is switched off, by hand or by the schedule, still proves itself: it stays lit during step 3 and
goes dark when the release has been kept.

"Go back" on the page does the same by hand: to the release before, or to the factory copy when there is none or
the display has already gone back to it by itself.

Up to step 2 the running release is untouched, so a power cut or a lost connection costs nothing. After it, a
pending release has two starts to prove itself. Below the two installed releases there is always the factory
copy, on the part of the card that updates never write to.

## Working on it

Docker is all that has to be installed; Go, Node and the C++ compiler run in containers.

```bash
make dev
```

builds the dashboard and starts the app without a panel at <http://localhost:8080>. Home shows the very frames
the panel would get. The first time it has a few drawn photos and, if it can reach the internet, Melbourne's
weather; what is changed is kept in `build/dev-data`, and deleting that starts afresh. Settings has a "Preview"
sheet with switches for what only the device can do: music, no internet, an unset clock, a full memory card, heat,
first-time setup and the stages of an update, and a field for the time the display pretends it is, which is how
Christmas Day is seen in June. "Special days" plays each of the four pieces on any day.

The preview is for content: it cannot show flicker, brightness or smoothness, which belong to the real panel. To
work on the dashboard alone, see [web/README.md](web/README.md).

| Command | What it does |
| --- | --- |
| `make test` | Checks the dashboard, vets the Go code and runs the quick tests. |
| `make web` | The dashboard alone: its checks, then its build. |
| `make test-panel` | Builds the real panel program and runs the app's side of the protocol against it, without hardware. |
| `make test-update` | Installs good and bad releases on a simulated device: a bad image, a failed health check, a lost connection, a power cut. Also updates a device from the previous version with an owner's settings, PIN, photos and forecast on the card, and goes back. About four minutes. |
| `make image` | Builds the release image. `docker run -p 8080:8080` on it is a preview, without weather because the image holds no certificates. |
| `make release-dir` | Puts a release and the selector in `build/`, for setting up a Pi. |
| `device/test/run.sh` | Sets up a container as if it were the Pi and drives the systemd units through their failures. About fifteen minutes. |

`dev/go` is the Go command, for example `dev/go test ./internal/scene/`.

### The API

The dashboard uses nothing but the routes in `internal/app/http.go`, all under `/api` and, but for the way in, behind
the PIN. The four screens are `planets`, `weather`, `photos` and `now-playing` everywhere: in the settings, the
schedule and the status.

- `POST /api/display {"layout": "weather"}` shows a screen now. `PATCH /api/settings {"layout": "weather"}` only
  chooses it, for when the schedule asks for nothing else.
- `GET /api/status` says under `display` what is `showing` and `because` of what; `until` when the schedule next
  changes what is seen, and what it shows `then` (both null when nothing is coming); and `by_hand` while something
  chosen by hand is seen instead of what the schedule asks for. `network.online` is the home Wi-Fi.
  `network.internet` turns false once two requests in a row to the weather service or Spotify got no answer; a display
  that uses neither asks nothing, so there it says no more than `online`. `storage.read_only` means that nothing is
  kept: a change is refused, or gone when the display is next unplugged.
- A new list of `schedule.entries` can name the list it was made from as `schedule.was`. If another phone has changed
  the schedule meanwhile, the answer is 409 and nothing is replaced.
- `PUT /api/pin` sets or changes the PIN, and `DELETE /api/pin {"current": "1234"}` takes it away.
- `GET /api/weather` has the present hour and the 24 after it, and seven days.
- `PUT /api/display/forecast-preview {"hour": "2026-12-24T15:00:00+11:00"}`, or `{"day": "2026-12-25"}`, shows
  that entry of the forecast on the panel for 20 seconds, so a page that is still looking asks again before then.
  `DELETE` ends it at once. An hour or a day that the kept forecast does not have is answered with 409. Meanwhile
  the status says `showing: "weather"` `because: "forecast"`.
- `display.christmas_countdown_offered` in the status is true on the days when `planets.christmas_countdown` in
  the settings has something to count.
- `GET /api/art/screens/{layout}` is a picture of a screen as the panel would draw it now, `/api/art/widgets/{widget}`
  one of a corner widget alone, and `/api/art/weather/rain-night.png` the panel's sign for a kind of weather.

### Adding a scene

A scene is one picture, moving or not. It is a type with one method, which paints a frame: see `Scene` in
`internal/scene/scene.go`.

1. Write a type with `Draw(f *frame.Frame, in *Inputs)`. Move things by `in.Tick`, take the time from
   `in.Now`, and allocate nothing.
2. Add one line to the `scenes` table in the same file. What shows it, and when, is up to
   `internal/director`.
3. Add it to the golden frames in `scene_test.go`, and make them with
   `dev/go test ./internal/scene/ -update`. Look at the PNGs in `internal/scene/testdata` before keeping them.

The pieces for special days (`internal/special`) and the transitions (`internal/director`) have golden frames of
the same kind. Adding `-look /src/build/look` to any of the three writes contact sheets there instead.

### Where things are

```
panel/      the panel program, and the protocol it speaks
cmd/        app, updater, selector: flags and start-up only
internal/   what they are made of
  frame, scene            pictures, with the letters and numbers on them
  special, orbit          the pieces for special days and when they are due, and where the planets are
  occasion                the days that are dressed up, and the snow, confetti and trimmings drawn over them
  frametest               golden frames and contact sheets, for tests
  director                which scene is on, and how one gives way to the next
  library, qr             photos and QR codes
  weather, sky, spotify   what comes from the internet
  wifi, pin, httpguard    first-time setup, and who may change things
  panelclient, preview    getting frames to the panel and to the dashboard
  app                     the render loop, the API, and everything joined together; also the preview's stand-ins
  webui                   the built dashboard, embedded
  thermal, device         keeping cool, and reading the Pi's own numbers
  settings, atomicfile    keeping things on the card
  registry, updater       installing a release
  release                 the selector's decisions
  bundle                  what a release directory holds
web/        the dashboard (React), with a simulated display to work against
docs/       the page Spotify's login comes back through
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
follow. The package has to be public: a device downloads it without an account. A tag with anything after the
number, such as `v0.5.0-rc1`, is published under its own name and never becomes `stable`.

To withdraw a release, move `stable` back to an earlier version. Devices then offer that one, and refuse to install
the withdrawn one even if they had already found it. It has to be 0.4.0 or later: the v0.2.x
versions are not made for these devices.

```bash
docker buildx imagetools create --prefer-index=false --tag ghcr.io/lahlan-h/celestial-melody:stable ghcr.io/lahlan-h/celestial-melody:v<earlier version>
```

## Setting up a Pi

[device/README.md](device/README.md) goes from a blank SD card to a running device, and says where everything
is kept and what to do when something is wrong.

## Preparing a display for its owner

From nothing to a display that can be given away, in this order. Each step names the place that has the details.

1. **Publish the release** it is to run, as in [Releasing](#releasing), and wait until GitHub Actions has moved
   `stable`: that is what the display updates from once it has left.
2. **Write the SD card and set the Pi up** from that version, with its tag checked out:
   [device/README.md, "From a blank SD card"](device/README.md#from-a-blank-sd-card). In short: Raspberry Pi Imager
   with your own Wi-Fi, three minutes for the first boot, then

   ```bash
   make release-dir
   ```

   ```bash
   device/install-release.sh provision build/release build/selector
   ```

3. **Put the Spotify keys on the card**, if it is to show music: the three `SPOTIFY_` lines of
   `/etc/celestial/device.env` on the Pi, then `sudo systemctl restart celestial-app.service` ([Spotify](#spotify)).
   They belong to the card: a reset keeps them, and nobody can add them once the display has left. Add the owner's
   Spotify account under "User Management" of the Spotify app too, or it cannot be linked.
4. **Check it on the hardware**: [device/acceptance/README.md](device/acceptance/README.md). Whatever else is left
   out, do an update from the published release (3.3): afterwards nobody can log in to mend the display, and an
   update is the only way a fix reaches it.
5. **Hand it over**: [stage 6](device/acceptance/README.md#stage-6-before-hand-over). It removes the Wi-Fi password
   that the Imager left on the card and ends with "Reset this display" in Settings, which forgets your Wi-Fi, the
   PIN, the Spotify login and the two dates, and shows the setup code. The photos and the other settings stay, so
   delete the photos first.
6. **What the owner does**: plugs it in, scans the code on the panel to join its hotspot, scans the next one for the
   setup page, and enters their Wi-Fi and a PIN ([how that goes](device/README.md#wi-fi-setup)). Spotify is linked
   in Settings afterwards.

## Licence

`panel` links [rpi-rgb-led-matrix](https://github.com/hzeller/rpi-rgb-led-matrix) and is distributed under the
GNU GPL, version 2 or later ([panel/COPYING](panel/COPYING)). The other programs talk to it only through a
socket.
