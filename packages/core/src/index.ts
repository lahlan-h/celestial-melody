import { env } from "./env";

import { startHotspot, removeHomeNetwork, isConnected, isHomeNetworkConfigured, ping } from "./wifi";
import { drawQR } from "@celestial-melody/display";
import { serve } from "@hono/node-server";
import app from "./server";

const { default: Matrix } = env.MATRIX_MIMIC
  ? await import("@celestial-melody/ada5407-mimic")
  : await import("@celestial-melody/ada5407");

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));

const PING_INTERVAL_MS = 1_000;
const CONNECT_TIMEOUT_MS = 300_000;
const CONNECT_INTERVAL_MS = 5_000;

const matrix = new Matrix();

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
}

/**
 * @celestial-melody default endpoint
 */
async function start(): Promise<void> {}

/**
 * @celestial-melody program entry point
 */
async function main(): Promise<void> {
  // Wait for Pi's NetworkManager to start running before continuing
  while (!(await ping())) await sleep(PING_INTERVAL_MS);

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
