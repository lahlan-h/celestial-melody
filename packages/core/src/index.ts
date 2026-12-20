import { env } from "./env";

import {
  animations,
  drawQR,
  drawAlbumArt,
  drawRecord,
  drawStatusIndicator,
  STARTUP_ANIMATION_MS,
} from "@celestial-melody/display";
import type { Frame, Scene } from "@celestial-melody/display";
import { serve } from "@hono/node-server";
import { Screen } from "./screen";
import app from "./server";
import { softwareUpdater } from "./software-update";
import { spotify } from "./spotify";

const { default: Matrix } = env.MATRIX_MIMIC
  ? await import("@celestial-melody/ada5407-mimic")
  : await import("@celestial-melody/ada5407");

const {
  startHotspot,
  removeHomeNetworks,
  isConnected,
  isHomeNetworkConfigured,
  getHomeNetworkIpAddress,
  ping,
} = env.WIFI_MIMIC ? await import("./wifi-mimic") : await import("./wifi");

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

const PING_INTERVAL_MS = 1_000;
const CONNECT_TIMEOUT_MS = 300_000;
const CONNECT_INTERVAL_MS = 5_000;
const LOGIN_INTERVAL_MS = 1_000;
const PLAYBACK_INTERVAL_MS = 3_000;

const RECORD_RADIANS_PER_MS = (env.RECORD_REVOLUTIONS_PER_MINUTE * 2 * Math.PI) / 60_000;

// One missed check is Wi-Fi or Spotify dropping out for a moment; this many in a row is worth showing
const FAILED_PLAYBACK_CHECKS_BEFORE_CONNECTION_TROUBLE = 3;

const UPDATED_STATUS_MS = 5_000;
const UPDATE_FAILED_STATUS_MS = 60_000;

const screen = new Screen(new Matrix());

// Docker stops the app with SIGTERM, which on its own ends the process without running the handler below
process.on("SIGTERM", () => process.exit(0));
// The panel goes on showing the last row it was sent once the app has gone, and one lit row looks like a
// fault. This runs however the app ends: an update, a reset, or a crash
process.on("exit", () => screen.turnOff());

/**
 * Returns a scene that is one picture, for as long as it is shown
 */
const still = (frame: Frame): Scene => ({ drawFrame: () => frame });

// Joining the Wi-Fi can outlast the startup animation. The logo with the boot's blinking dot says the
// display is still starting rather than stuck, until the next scene takes its place
const stillStarting: Scene = {
  drawFrame(elapsedMs) {
    return drawStatusIndicator(animations.resting.drawFrame(elapsedMs), "starting", elapsedMs);
  },
};

/**
 * Executes when joining a Wi-Fi network fails, and resets Pi for another attempt
 */
export async function onJoinFailed(): Promise<void> {
  await removeHomeNetworks();
  await startHotspot(env.HOTSPOT_SSID, env.HOTSPOT_PASSWORD);
  screen.showStatus("wifiDetailsWrong");
}

/**
 * Starts installing the newest version of celestial-melody, and shows on the panel that it is under way.
 * A successful install restarts the display, so the only ending seen from here is a failed one
 */
export function startSoftwareUpdate(): void {
  screen.showStatus("updating");

  softwareUpdater.install().catch((error) => {
    console.error(error);
    screen.hideStatus("updating");
    screen.showStatusFor("updateFailed", UPDATE_FAILED_STATUS_MS);
  });
}

/**
 * Starts the hotspot, shows the setup QR and waits until the Pi has joined the home Wi-Fi
 */
async function setupWiFi(): Promise<void> {
  await removeHomeNetworks();
  await startHotspot(env.HOTSPOT_SSID, env.HOTSPOT_PASSWORD);

  // 10.42.0.1 is NetworkManager's default hotspot address
  screen.show(still(drawQR(`http://10.42.0.1:${env.PORT}`)));

  // The API joins the network; this only waits for it to succeed
  while (!(await isConnected())) await sleep(CONNECT_INTERVAL_MS);

  screen.hideStatus("wifiDetailsWrong");
}

/**
 * Shows the login QR and waits until the user has logged in to Spotify from their phone
 */
async function setupSpotify(): Promise<void> {
  screen.show(still(drawQR(`http://${await getHomeNetworkIpAddress()}:${env.PORT}`)));

  // The API completes the login; this only waits for it to succeed
  while (!spotify.isLoggedIn()) await sleep(LOGIN_INTERVAL_MS);
}

/**
 * Downloads a track's album art from Spotify
 */
async function fetchAlbumArt(albumArtUrl: string): Promise<Frame> {
  const response = await fetch(albumArtUrl);
  if (!response.ok) throw new Error(`Album art request failed: ${response.status}`);

  return drawAlbumArt(new Uint8Array(await response.arrayBuffer()));
}

/**
 * Spins the album art of whatever is playing on Spotify, stops the record when the music pauses, and
 * rests on the logo when nothing is playing. Returns once Spotify has logged the display out
 */
async function spinRecord(): Promise<void> {
  let albumArtUrl: string | undefined;
  let albumArt: Frame | undefined;
  let isSpinning = false;
  let rotationRadians = 0;
  let lastDrawnAtElapsedMs = 0;
  let failedPlaybackChecksInARow = 0;

  screen.show({
    drawFrame(elapsedMs) {
      // Turned by the time that has passed rather than by a set amount a frame, so a late frame shows the
      // record where it should be by then instead of slowing it down
      if (isSpinning) rotationRadians += RECORD_RADIANS_PER_MS * (elapsedMs - lastDrawnAtElapsedMs);
      lastDrawnAtElapsedMs = elapsedMs;

      return albumArt ? drawRecord(albumArt, rotationRadians) : animations.resting.drawFrame(elapsedMs);
    },
  });

  while (spotify.isLoggedIn()) {
    try {
      const playback = await spotify.getPlayback();

      if (!playback) albumArt = undefined;
      else if (playback.albumArtUrl !== albumArtUrl) albumArt = await fetchAlbumArt(playback.albumArtUrl);

      albumArtUrl = playback?.albumArtUrl;
      isSpinning = playback?.isPlaying ?? false;

      failedPlaybackChecksInARow = 0;
      screen.hideStatus("connectionTrouble");
    } catch (error) {
      // Wi-Fi and Spotify both drop out now and then. The record carries on and the next check tries again
      console.error(error);

      failedPlaybackChecksInARow++;
      if (failedPlaybackChecksInARow === FAILED_PLAYBACK_CHECKS_BEFORE_CONNECTION_TROUBLE) {
        screen.showStatus("connectionTrouble");
      }
    }

    await sleep(PLAYBACK_INTERVAL_MS);
  }

  screen.hideStatus("connectionTrouble");
}

/**
 * @celestial-melody default endpoint
 */
async function start(): Promise<void> {
  while (true) {
    if (!spotify.isLoggedIn()) await setupSpotify();

    await spinRecord();
  }
}

/**
 * @celestial-melody program entry point
 */
async function main(): Promise<void> {
  // Nothing else draws until Wi-Fi is sorted out below, so the animation plays while that happens
  screen.show(animations.startup);

  const startupAnimationIsOver = sleep(STARTUP_ANIMATION_MS).then(() => screen.show(stillStarting));

  // Wait for Pi's NetworkManager to start running before continuing
  while (!(await ping())) await sleep(PING_INTERVAL_MS);

  // Serve the Pi's frontend and API
  serve({ fetch: app.fetch, port: env.PORT });

  const isHomeWiFiConfigured = await isHomeNetworkConfigured();

  // Give NetworkManager time to auto-join saved home Wi-Fi. Timed with performance.now() as the Pi's date
  // can jump forward by hours while this waits, which would end the wait at once
  if (isHomeWiFiConfigured) {
    const deadline: number = performance.now() + CONNECT_TIMEOUT_MS;
    while (!(await isConnected()) && performance.now() < deadline) await sleep(CONNECT_INTERVAL_MS);
  }

  await startupAnimationIsOver;

  // A software update ends by restarting the display, so this is the first chance to show how it went
  const lastInstallState = softwareUpdater.getInstallState();
  if (lastInstallState === "installed") screen.showStatusFor("updated", UPDATED_STATUS_MS);
  if (lastInstallState === "failed") screen.showStatusFor("updateFailed", UPDATE_FAILED_STATUS_MS);

  if (!(await isConnected())) await setupWiFi();

  await start();
}

await main().catch((error) => {
  console.error(error);
  process.exit(1);
});
