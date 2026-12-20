<h1 style="color: #abd7e5;" align="center">celestial-melody</h1>

<p align="center">A wall-mounted LED matrix displaying spinning records in real time, synced with whatever you're listening to on Spotify.</p>

<p align="center">
  <img src="https://img.shields.io/badge/status-in%20development-yellow" alt="status"/>
  <img src="https://img.shields.io/badge/spotify-integration-1DB954?style=flat&logo=spotify&logoColor=white" alt="Spotify"/>

<p align="center">
  <img src="celestial-melody-icon.png" style="border: 1px solid #abd7e5; border-radius: 7px; padding: 12px;"/>
</p>

## Developers!!


### Running on a Mac

The matrix and Wi-Fi both have mimics, so the whole flow runs without a Pi.

```bash
cp packages/core/.env.example packages/core/.env
npm install
npm run build --workspace @celestial-melody/web
npm run dev --workspace @celestial-melody/core
```

`npm run check-types` and `npm test` check every package, and are what GitHub runs on every push.

### Spotify login

Spotify only redirects a login to an HTTPS address, and the display is plain HTTP on the home network. The
page in `docs/spotify-callback` is that HTTPS address: it passes Spotify's reply on to the display.

1. Host `docs/` on GitHub Pages (Settings > Pages > Deploy from a branch > `main` > `/docs`).
2. Add the page's address as a redirect URI in the Spotify dashboard, e.g.
   `https://lahlan-h.github.io/celestial-melody/spotify-callback/`.
3. Set `SPOTIFY_REDIRECT_URI` to that same address.

### Releasing a version

The display only ever changes by getting a new image, so a release is the one way to change it. Every push
to `main` is type-checked and tested, and a version tag also publishes an arm64 image to
`ghcr.io/lahlan-h/celestial-melody` as both `latest` and that version.

```bash
npm version patch
```

```bash
git push --follow-tags
```

`npm version patch` raises the version in `package.json` (`0.1.0` to `0.1.1`), commits it as
`release v0.1.1` and tags that commit `v0.1.1`. Use `minor` or `major` in its place for a bigger step. The
first release has no version to raise, so tag it by hand: `git tag v0.1.0 && git push origin main v0.1.0`.

Watchtower runs beside celestial-melody on the Pi and never updates by itself. The settings page shows the
version the display is running and when a newer one is ready, and its Install update button has Watchtower
swap the running container over. A blue light circles in the panel's corner while the new version
downloads, and the settings page follows along. The display restarts into the new version with a green dot,
or stays on the old one with a red dot and the settings page saying the update couldn't be installed.
Wi-Fi details live in the Pi's NetworkManager and everything else the display remembers lives in a volume,
so an update needs no setup again.

### Trying a change on the Pi

A release is the only way to change a display that has been given away, so try a change on the real panel
before releasing it:

```bash
pi/try.sh
```

```bash
pi/try.sh released
```

`pi/try.sh` copies this checkout's code to the Pi and restarts the display running it, over one SSH
connection. `pi/try.sh released` goes back to the released image's own code. To see where the Pi's time
and memory go, before and after a change, play a song and run:

```bash
ssh pi@celestial.local 'bash -s' < pi/measure.sh
```

### Setting up a Pi from a freshly wiped SD card

1. Flash the card with Raspberry Pi Imager: Raspberry Pi Zero 2 W, Raspberry Pi OS Lite (64-bit). In its
   settings give it the hostname `celestial`, the user `pi`, your own Wi-Fi, and SSH with your public key.
2. Put the card in the Pi, power it and give its first boot a couple of minutes.
3. Fill in `packages/core/.env` (a copy of `.env.example`, with `PORT=80`), then from this folder copy
   over everything the Pi needs:

   ```bash
   ssh pi@celestial.local mkdir -p celestial-melody
   ```

   ```bash
   scp -r compose.yaml pi packages/core/.env pi@celestial.local:celestial-melody/
   ```

4. Set the Pi up and restart it:

   ```bash
   ssh -t pi@celestial.local "sudo celestial-melody/pi/setup.sh && sudo reboot"
   ```

   `pi/setup.sh` installs Docker, blacklists the Pi's sound module (the matrix driver exits while it is
   loaded), keeps a CPU core free for refreshing the panel, turns off Wi-Fi power saving, Bluetooth and
   cloud-init, installs the boot dot and starts the newest released image. It is safe to run again, which
   is also how a Pi set up for an earlier version gets what a later `pi/` folder adds.
5. Watch it start, as below. With the Wi-Fi from step 1 it skips Wi-Fi setup and shows the QR code for
   linking Spotify.

`compose.yaml` and `.env` are only read when the containers are first made. After that, nothing on the Pi
needs touching again.

### How the display starts

1. **Power.** About fifteen seconds in, `pi/boot_dot.py` starts blinking a blue dot in the panel's top
   right corner, a second on and a second off, for as long as the Pi takes to boot, which is most of a
   minute.
2. **celestial-melody starts.** The dot bursts into stardust, which swirls into the planet's ring. The
   planet forms, flings out the logo's six stars, and the logo fades away. With the Wi-Fi still joining
   when the animation ends, the logo rests on the panel with the dot blinking in its corner.
3. **Wi-Fi.** With no home Wi-Fi saved, or none joined within five minutes, the display starts its setup
   hotspot and shows a QR code for joining it. The setup page asks for the home Wi-Fi and a 4 digit PIN.
4. **Spotify.** Until Spotify is linked the display shows a QR code for its own page, which asks for the
   PIN and then for the Spotify login. After that it shows the record, and that page becomes the settings.

Docker starts both containers again after a power cut, so the display never needs starting by hand.

### What the dot in the corner means

Once it is running the display shows the record while a song plays, holds it still while the song is
paused, and rests on its logo when nothing is playing. Anything else it has to say is a dot in the panel's
top right corner:

| Dot                        | What the display is saying                                         |
| -------------------------- | ------------------------------------------------------------------ |
| Blue, blinking slowly      | It is starting                                                     |
| Blue, circling             | It is installing an update                                         |
| Green, for a few seconds   | It has just restarted into a new version                           |
| Red, for a minute          | An update couldn't be installed. The settings page says so too     |
| Amber                      | It can't reach Spotify, and is showing what it last knew           |
| Red, blinking quickly      | The Wi-Fi details from setup didn't work. Setup has started again  |

### Giving the display away

1. A Spotify app in development mode only works for the accounts listed under User Management in the
   Spotify dashboard, so add whoever the display is for.
2. Raspberry Pi OS saves the Wi-Fi from the Imager where cloud-init and netplan can put it back on the next
   boot. Stop them, so the display really does forget it:

   ```bash
   ssh -t pi@celestial.local "sudo touch /etc/cloud/cloud-init.disabled && sudo rm -f /etc/netplan/50-cloud-init.yaml"
   ```

3. Press Reset device on the settings page. It forgets your Wi-Fi, your Spotify login and the PIN.
4. Unplug the display and plug it back in, to see what its owner will: the blinking dot, the startup
   animation, and then the setup QR code with `celestial-melody-setup` among the Wi-Fi networks on your
   phone.

A forgotten PIN needs no SSH. Power the display on with its Wi-Fi out of reach (the router off, say) and
after five minutes it starts setup again, which asks for the Wi-Fi and a new PIN. Spotify stays linked.

### Adding a feature

A photo album, say. Whoever has the display can't change anything but the image, which decides where each
part of a feature goes:

- **What it remembers** goes in `packages/core/src/config.ts`, optional or with a default, as the new
  version starts with the config the old one saved. Files go beside it in `packages/core/data`, the folder
  that outlives an update. Never a new required `.env` variable: Watchtower starts the new container with
  the old container's environment, and the display would restart forever without it.
- **What it draws** is a function in `packages/display/src` that returns a `Frame`, with its test beside it
  (see `record.ts`), or an animation or a status indicator, as below.
- **When it draws** is decided in `start()` in `packages/core/src/index.ts`, which puts a `Scene` on the
  panel with `screen.show()`. The render loop in `screen.ts` does the rest, and never needs editing.
- **Its API** is a route in `packages/core/src/server.ts` behind `requireUnlock`, with what it sends and
  receives in `packages/types/src/api.ts`.
- **Its settings** are a `Group` of `Row`, `Toggle` and `Action` in `packages/web/pages/Settings.tsx`.

Then release it, and press Install update on the display's settings page.

#### Adding an animation

An animation is one file in `packages/display/src/animations` that exports a `Scene`. It is asked for its
picture thirty times a second, with how long it has been showing:

```ts
// packages/display/src/animations/sunrise.ts
import { addLight, createFrame } from "../frame";
import { WIDTH, HEIGHT } from "../types";
import type { Scene } from "../types";

const SUNRISE_MS = 4000;
const SUN_COLOR = 0xffb450;

/**
 * Warm light climbs the panel from its bottom row
 */
export const sunrise: Scene = {
  drawFrame(elapsedMs) {
    const frame = createFrame();
    const rowsLit = Math.min(HEIGHT, Math.floor((elapsedMs / SUNRISE_MS) * HEIGHT));

    for (let y = HEIGHT - rowsLit; y < HEIGHT; y++) {
      for (let x = 0; x < WIDTH; x++) addLight(frame, x, y, SUN_COLOR, 0.2);
    }

    return frame;
  },
};
```

Register it with one line in `animations/index.ts`, `export const animations = { startup, resting, sunrise }`,
and it plays wherever core calls `screen.show(animations.sunrise)`. The logo's own pieces are there to
draw with: `drawPlanet`, `drawStar` and `drawRingGlint` in `logo.ts`.

#### Adding a status indicator

A status indicator is one line in `statusIndicators` in `packages/display/src/status-indicators.ts`: a
colour, and one of the patterns above it (`steady`, `blink` or `circling`).

```ts
  playlistSaved: { color: 0xff00ff, pattern: blink(250) },
```

A new pattern is a function beside those, from how long the status has been showing to how bright each of
the dot's nine pixels is. Core then shows the status with `screen.showStatus("playlistSaved")` until
`screen.hideStatus("playlistSaved")`, or for a set time with `screen.showStatusFor("playlistSaved", 3_000)`.
The newest status shown is the one drawn, over whatever scene is on the panel.
