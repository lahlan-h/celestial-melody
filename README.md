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

### Spotify login

Spotify only redirects a login to an HTTPS address, and the display is plain HTTP on the home network. The
page in `docs/spotify-callback` is that HTTPS address: it passes Spotify's reply on to the display.

1. Host `docs/` on GitHub Pages (Settings > Pages > Deploy from a branch > `main` > `/docs`).
2. Add the page's address as a redirect URI in the Spotify dashboard, e.g.
   `https://lahlan-h.github.io/celestial-melody/spotify-callback/`.
3. Set `SPOTIFY_REDIRECT_URI` to that same address.

### Running on the Pi

Every push to `main` builds an arm64 image and publishes it to `ghcr.io/lahlan-h/celestial-melody`.
Watchtower runs beside it on the Pi and never updates by itself: the settings page shows when a new image
is ready, and its Update button has Watchtower swap the running container over to it. Wi-Fi details live in
the Pi's NetworkManager and the Spotify login lives in a volume, so an update needs no setup again.

On a Pi with 64-bit Raspberry Pi OS:

1. Install Docker with `sudo apt-get install -y docker.io docker-compose`, then let your user run it with
   `sudo usermod -aG docker $USER`.
2. Blacklist the Pi's sound module, as the matrix driver exits while it is loaded (`dtparam=audio=off` alone
   doesn't stop it loading):
   `echo blacklist snd_bcm2835 | sudo tee /etc/modprobe.d/blacklist-rgb-matrix.conf && sudo update-initramfs -u`
3. Add `isolcpus=3` to the end of the line in `/boot/firmware/cmdline.txt`, which keeps a core free for
   refreshing the panel, then reboot.
4. Copy `compose.yaml` to the Pi, and `packages/core/.env.example` beside it as `.env`.
5. Fill in `.env`, with `MATRIX_MIMIC=false`, `WIFI_MIMIC=false` and a long random
   `WATCHTOWER_HTTP_API_TOKEN`.
6. `docker login ghcr.io` with a token that has `read:packages` (the image is private).
7. `docker compose up -d`
