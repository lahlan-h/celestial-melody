import { env } from "./env";

import { serveStatic } from "@hono/node-server/serve-static";
import type { Status, SoftwareUpdate } from "@celestial-melody/types";
import { Hono } from "hono";
import { deleteConfig } from "./config";
import { onJoinFailed } from "./index";
import { spotify } from "./spotify";
import { isSoftwareUpdateAvailable, installSoftwareUpdate } from "./software-update";

const { isConnected, joinNetwork, stopHotspot, removeHomeNetwork } = env.WIFI_MIMIC
  ? await import("./wifi-mimic")
  : await import("./wifi");

const app = new Hono();

/**
 * Returns whether the Pi is on the home Wi-Fi and logged in to Spotify
 */
app.get("/api/status", async (c) => {
  const status: Status = {
    connection: (await isConnected()) ? "connected" : "disconnected",
    isSpotifyLoggedIn: spotify.isLoggedIn(),
  };
  return c.json(status);
});

/**
 * Takes the home Wi-Fi details from the setup page and starts joining that network.
 */
app.post("/api/connect", async (c) => {
  const { ssid, password, pin } = await c.req.json();

  // Write the pin to the devices config

  // Joining drops the hotspot this request arrived on, so reply first and join a moment later.
  setTimeout(async () => {
    try {
      await stopHotspot();
      await joinNetwork(ssid, password);
    } catch {
      await onJoinFailed();
    }
  }, 1000);

  return c.json({ ok: true });
});

app.post("/api/login", async (c) => {
  return c.json({ ok: true });
});

/**
 * Sends the phone to Spotify to approve this device
 */
app.get("/api/spotify/login", (c) => {
  // The address the phone reached the Pi on is the address Spotify's redirect has to come back to
  const deviceOrigin = new URL(c.req.url).origin;
  return c.redirect(spotify.createLoginUrl(deviceOrigin));
});

/**
 * Takes the phone back from Spotify, by way of the HTTPS relay page, and completes the login
 */
app.get("/api/spotify/callback", async (c) => {
  const { code, state, error } = c.req.query();

  if (error) return c.text(`Spotify login failed: ${error}`, 400);

  await spotify.completeLogin(code, state);
  return c.redirect("/");
});

/**
 * Returns whether a newer version of celestial-melody is ready to install
 */
app.get("/api/software-update", async (c) => {
  const softwareUpdate: SoftwareUpdate = { isAvailable: await isSoftwareUpdateAvailable() };
  return c.json(softwareUpdate);
});

/**
 * Installs the newest version of celestial-melody, which restarts the display
 */
app.post("/api/software-update", async (c) => {
  await installSoftwareUpdate();
  return c.json({ ok: true });
});

/**
 * Forgets the Spotify login and the home Wi-Fi, which takes the display back to its first-time setup
 */
app.post("/api/factory-reset", async (c) => {
  deleteConfig();

  // Forgetting the Wi-Fi drops the network this request arrived on, so reply first and reset a moment later.
  setTimeout(async () => {
    await removeHomeNetwork();
    // Docker starts the app again, which finds nothing saved and begins setup
    process.exit(0);
  }, 1000);

  return c.json({ ok: true });
});

/**
 * Returns @celestial-melody/web for all other routes
 */
app.use("/*", serveStatic({ root: "../web/dist" }));

export default app;
