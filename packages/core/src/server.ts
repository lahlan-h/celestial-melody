import { serveStatic } from "@hono/node-server/serve-static";
import { isConnected } from "./wifi";
import { Hono } from "hono";

import type { Status } from "@celestial-melody/types";

const app = new Hono();

/**
 * Returns the Raspberry Pi's current mode
 */
app.get("/api/status", async (c) => {
  const status: Status = { connection: (await isConnected()) ? "connected" : "disconnected" };
  return c.json(status);
});

/**
 * Returns @celestial-melody/web for all other routes
 */
app.use("/*", serveStatic({ root: "../web/dist" }));

export default app;
