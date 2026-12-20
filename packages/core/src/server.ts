import { env } from "./env";

import { serveStatic } from "@hono/node-server/serve-static";
import type { DeviceDetails, SoftwareUpdate, Status } from "@celestial-melody/types";
import { Hono } from "hono";
import { getCookie, setCookie } from "hono/cookie";
import { createMiddleware } from "hono/factory";
import { z } from "zod";
import { deleteConfig } from "./config";
import { onJoinFailed, startSoftwareUpdate } from "./index";
import { isUnlocked, savePin, unlock } from "./pin";
import { spotify } from "./spotify";
import { SOFTWARE_VERSION, softwareUpdater } from "./software-update";

const { isConnected, joinNetwork, stopHotspot, removeHomeNetworks, getHomeNetworkName } = env.WIFI_MIMIC
  ? await import("./wifi-mimic")
  : await import("./wifi");

const SESSION_COOKIE = "settings_session";

const connectRequestSchema = z.object({
  ssid: z.string().min(1),
  password: z.string().min(1),
  pin: z.string().regex(/^\d{4}$/),
});

const unlockRequestSchema = z.object({ pin: z.string() });

const app = new Hono();

/**
 * Turns away a phone that hasn't entered the settings PIN
 */
const requireUnlock = createMiddleware(async (c, next) => {
  if (!isUnlocked(getCookie(c, SESSION_COOKIE))) return c.json({ error: "Settings are locked" }, 401);

  await next();
});

/**
 * Returns how far through setup the display is, and whether this phone has entered the settings PIN
 */
app.get("/api/status", async (c) => {
  const status: Status = {
    connection: (await isConnected()) ? "connected" : "disconnected",
    isSpotifyLoggedIn: spotify.isLoggedIn(),
    isUnlocked: isUnlocked(getCookie(c, SESSION_COOKIE)),
  };
  return c.json(status);
});

/**
 * Takes the home Wi-Fi details and settings PIN from the setup page and starts joining that network.
 */
app.post("/api/connect", async (c) => {
  // Setup is over once the display is on the home Wi-Fi, and from then on its PIN can't be replaced here
  if (await isConnected()) return c.json({ error: "The display is already set up" }, 409);

  const { ssid, password, pin } = connectRequestSchema.parse(await c.req.json());

  await savePin(pin);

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

/**
 * Checks the settings PIN and, when it is right, lets this phone see and change settings
 */
app.post("/api/unlock", async (c) => {
  const { pin } = unlockRequestSchema.parse(await c.req.json());
  const attempt = await unlock(pin);

  if (attempt.outcome === "locked-out") return c.json({ error: "Too many wrong PINs" }, 429);
  if (attempt.outcome === "wrong-pin") return c.json({ error: "Wrong PIN" }, 401);

  setCookie(c, SESSION_COOKIE, attempt.sessionToken, { httpOnly: true, sameSite: "Lax", path: "/" });
  return c.json({ ok: true });
});

/**
 * Sends the phone to Spotify to approve this device
 */
app.get("/api/spotify/login", requireUnlock, (c) => {
  // The address the phone reached the Pi on is the address Spotify's redirect has to come back to
  const deviceOrigin = new URL(c.req.url).origin;
  return c.redirect(spotify.createLoginUrl(deviceOrigin));
});

/**
 * Takes the phone back from Spotify, by way of the HTTPS relay page, and completes the login
 */
app.get("/api/spotify/callback", async (c) => {
  const { code, state, error } = c.req.query();

  try {
    // Spotify sends an error in place of a code when the user turns the login down
    if (error) throw new Error(`Spotify login failed: ${error}`);

    // Only a login that an unlocked phone started has a state that completeLogin() accepts
    await spotify.completeLogin(code, state);
  } catch (loginError) {
    console.error(loginError);
    // The link page says the login didn't work and offers it again
    return c.redirect("/?spotify-login=failed");
  }

  return c.redirect("/");
});

/**
 * Returns what the settings page shows about the display
 */
app.get("/api/device-details", requireUnlock, async (c) => {
  const deviceDetails: DeviceDetails = {
    spotifyAccountName: await spotify.getAccountName(),
    homeWiFiName: await getHomeNetworkName(),
    softwareVersion: SOFTWARE_VERSION,
  };
  return c.json(deviceDetails);
});

/**
 * Returns whether a newer version of celestial-melody is ready to install, and how installing one is going
 */
app.get("/api/software-update", requireUnlock, async (c) => {
  const installState = softwareUpdater.getInstallState();

  const softwareUpdate: SoftwareUpdate = {
    // The update being installed is the one that was available, and Watchtower is busy downloading it
    isAvailable: installState === "installing" || (await softwareUpdater.isUpdateAvailable()),
    installState,
  };
  return c.json(softwareUpdate);
});

/**
 * Starts installing the newest version of celestial-melody, which ends by restarting the display
 */
app.post("/api/software-update", requireUnlock, (c) => {
  // A second tap of the button asks for the install that is already under way
  if (softwareUpdater.getInstallState() !== "installing") startSoftwareUpdate();

  return c.json({ ok: true });
});

/**
 * Forgets the Spotify login, the settings PIN and the home Wi-Fi, which takes the display back to its
 * first-time setup
 */
app.post("/api/factory-reset", requireUnlock, async (c) => {
  deleteConfig();

  // Forgetting the Wi-Fi drops the network this request arrived on, so reply first and reset a moment later.
  setTimeout(async () => {
    await removeHomeNetworks();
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
