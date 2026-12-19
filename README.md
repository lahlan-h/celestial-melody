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
swap the running container over. Wi-Fi details live in the Pi's NetworkManager and everything else the
display remembers lives in a volume, so an update needs no setup again.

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
   loaded), keeps a CPU core free for refreshing the panel, turns off Wi-Fi power saving, installs the
   boot light and starts the newest released image. It is safe to run again.
5. Watch it start, as below. With the Wi-Fi from step 1 it skips Wi-Fi setup and shows the QR code for
   linking Spotify.

`compose.yaml` and `.env` are only read when the containers are first made. After that, nothing on the Pi
needs touching again.

### How the display starts

1. **Power.** Within a few seconds `pi/boot_light.py` lights one blue row of the logo. The panel holds a row
   without being refreshed, so it stays lit while the Pi boots, which takes a minute or two.
2. **celestial-melody starts.** The rest of the logo opens out from that row, its stars come out, and it
   fades away.
3. **Wi-Fi.** With no home Wi-Fi saved, or none joined within five minutes, the display starts its setup
   hotspot and shows a QR code for joining it. The setup page asks for the home Wi-Fi and a 4 digit PIN.
4. **Spotify.** Until Spotify is linked the display shows a QR code for its own page, which asks for the
   PIN and then for the Spotify login. After that it shows the record, and that page becomes the settings.

Docker starts both containers again after a power cut, so the display never needs starting by hand.

### Giving the display away

1. A Spotify app in development mode only works for the accounts listed under User Management in the
   Spotify dashboard, so add whoever the display is for.
2. Raspberry Pi OS saves the Wi-Fi from the Imager where cloud-init and netplan can put it back on the next
   boot. Stop them, so the display really does forget it:

   ```bash
   ssh -t pi@celestial.local "sudo touch /etc/cloud/cloud-init.disabled && sudo rm -f /etc/netplan/50-cloud-init.yaml"
   ```

3. Press Reset device on the settings page. It forgets your Wi-Fi, your Spotify login and the PIN.
4. Unplug the display and plug it back in, to see what its owner will: the boot light, the logo, and then
   the setup QR code with `celestial-melody-setup` among the Wi-Fi networks on your phone.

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
  (see `record.ts` and `startup-animation.ts`).
- **When it draws** is decided in `start()` in `packages/core/src/index.ts`.
- **Its API** is a route in `packages/core/src/server.ts` behind `requireUnlock`, with what it sends and
  receives in `packages/types/src/api.ts`.
- **Its settings** are a `Group` of `Row`, `Toggle` and `Action` in `packages/web/pages/Settings.tsx`.

Then release it, and press Install update on the display's settings page.
