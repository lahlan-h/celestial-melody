import { env } from "./env";

import { drawQR, drawAlbumArt, drawRecord, drawErrorDot, WIDTH, HEIGHT } from "@celestial-melody/display";
import type { Frame } from "@celestial-melody/display";
import { serve } from "@hono/node-server";
import app from "./server";
import { spotify } from "./spotify";

const { default: Matrix } = env.MATRIX_MIMIC
  ? await import("@celestial-melody/ada5407-mimic")
  : await import("@celestial-melody/ada5407");

const {
  startHotspot,
  removeHomeNetwork,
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

const FRAMES_PER_SECOND = 30;
const RECORD_REVOLUTIONS_PER_MINUTE = 100 / 3; // An LP turns at 33 1/3 RPM
const RECORD_RADIANS_PER_FRAME = (RECORD_REVOLUTIONS_PER_MINUTE * 2 * Math.PI) / 60 / FRAMES_PER_SECOND;

// Matrix Defintions
const matrix = new Matrix();
const ERROR_BLINK_MS = 500;
let errorBlink: NodeJS.Timeout | undefined;

/**
 * Executes when joining a Wi-Fi network fails, and resets Pi for another attempt
 */
export async function onJoinFailed(): Promise<void> {
  await removeHomeNetwork();
  await startHotspot(env.HOTSPOT_SSID, env.HOTSPOT_PASSWORD);
  startErrorBlink();
}

/**
 * Blinks a red dot over whatever the matrix is showing
 */
function startErrorBlink(): void {
  // check if display is already blinking
  if (errorBlink) return;

  const currentFrame = matrix.getFrame();
  let isDotVisible = false;

  errorBlink = setInterval(() => {
    matrix.show(isDotVisible ? drawErrorDot(currentFrame) : currentFrame);
    isDotVisible = !isDotVisible;
  }, ERROR_BLINK_MS);
}

/**
 * Stops the error dot; the next matrix.show() draws over it
 */
function stopErrorBlink(): void {
  clearInterval(errorBlink);
  errorBlink = undefined;
}

/**
 * Starts the hotspot, shows the setup QR and waits until the Pi has joined the home Wi-Fi
 */
async function setupWiFi(): Promise<void> {
  await removeHomeNetwork();
  await startHotspot(env.HOTSPOT_SSID, env.HOTSPOT_PASSWORD);

  // 10.42.0.1 is NetworkManager's default hotspot address
  const hotspotQrFrame = drawQR(`http://10.42.0.1:${env.PORT}`);
  matrix.setBrightness(50);
  matrix.show(hotspotQrFrame);

  // The API joins the network; this only waits for it to succeed
  while (!(await isConnected())) await sleep(CONNECT_INTERVAL_MS);

  stopErrorBlink();
}

/**
 * Shows the login QR and waits until the user has logged in to Spotify from their phone
 */
async function setupSpotify(): Promise<void> {
  const loginQrFrame = drawQR(`http://${await getHomeNetworkIpAddress()}:${env.PORT}`);
  matrix.show(loginQrFrame);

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
 * Spins the album art of whatever is playing on Spotify, and stops the record when the music pauses
 */
async function spinRecord(): Promise<void> {
  const emptyFrame: Frame = new Array(WIDTH * HEIGHT).fill(0x000000);

  let albumArtUrl: string | undefined;
  let albumArt: Frame | undefined;
  let isSpinning = false;
  let rotationRadians = 0;

  setInterval(() => {
    if (isSpinning) rotationRadians += RECORD_RADIANS_PER_FRAME;
    matrix.show(albumArt ? drawRecord(albumArt, rotationRadians) : emptyFrame);
  }, 1000 / FRAMES_PER_SECOND);

  while (true) {
    const playback = await spotify.getPlayback();

    if (!playback) albumArt = undefined;
    else if (playback.albumArtUrl !== albumArtUrl) albumArt = await fetchAlbumArt(playback.albumArtUrl);

    albumArtUrl = playback?.albumArtUrl;
    isSpinning = playback?.isPlaying ?? false;

    await sleep(PLAYBACK_INTERVAL_MS);
  }
}

/**
 * @celestial-melody default endpoint
 */
async function start(): Promise<void> {
  if (!spotify.isLoggedIn()) await setupSpotify();

  await spinRecord();
}

/**
 * @celestial-melody program entry point
 */
async function main(): Promise<void> {
  // Wait for Pi's NetworkManager to start running before continuing
  while (!(await ping())) await sleep(PING_INTERVAL_MS);

  // TODO - create projects .config file

  // Serve the Pi's frontend and API
  serve({ fetch: app.fetch, port: env.PORT });

  const isHomeWiFiConfigured = await isHomeNetworkConfigured();

  // Give NetworkManager time to auto-join saved home Wi-Fi
  if (isHomeWiFiConfigured) {
    const deadline: number = Date.now() + CONNECT_TIMEOUT_MS;
    while (!(await isConnected()) && Date.now() < deadline) await sleep(CONNECT_INTERVAL_MS);
  }

  if (!(await isConnected())) await setupWiFi();

  await start();
}

await main().catch((error) => {
  console.error(error);
  process.exit(1);
});
