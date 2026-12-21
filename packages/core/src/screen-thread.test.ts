import assert from "node:assert/strict";
import { test } from "node:test";

import { createFrame, drawQR, isSameFrame } from "@celestial-melody/display";
import type { Frame } from "@celestial-melody/display";

// Read by the drawing thread as it starts. The stand-in panel has it send its frames back here
Object.assign(process.env, {
  MATRIX_MIMIC: "true",
  WIFI_MIMIC: "true",
  SPOTIFY_CLIENT_ID: "client-id",
  SPOTIFY_CLIENT_SECRET: "client-secret",
  SPOTIFY_REDIRECT_URI: "https://example.com/spotify-callback",
  HOTSPOT_SSID: "celestial-melody",
  HOTSPOT_PASSWORD: "hotspot-password",
  PORT: "8080",
});

const { ScreenThread } = await import("./screen-thread");

const QR_URL = "http://10.42.0.1:8080";
const FRAME_TIMEOUT_MS = 10_000;

test("the drawing thread draws the scene it is asked for, and turned off leaves the panel dark", async () => {
  const framesShown: Frame[] = [];
  let tellFrameShown = () => {};
  const screen = new ScreenThread({
    show(frame) {
      framesShown.push(frame);
      tellFrameShown();
    },
  });

  await screen.isReady;
  assert.equal(framesShown.length, 0);

  const qrShown = new Promise<void>((resolve) => (tellFrameShown = resolve));
  screen.show({ name: "qr", url: QR_URL });
  await Promise.race([qrShown, failAfter(FRAME_TIMEOUT_MS)]);
  assert.ok(isSameFrame(framesShown[0], drawQR(QR_URL)));

  const framesShownBeforeTurningOff = framesShown.length;
  screen.turnOff();
  // The dark frames were sent while this thread waited in turnOff, and arrive once it lets go
  await new Promise((resolve) => setTimeout(resolve, 200));

  assert.ok(framesShown.length > framesShownBeforeTurningOff);
  assert.ok(isSameFrame(framesShown.at(-1)!, createFrame()));
});

function failAfter(ms: number): Promise<never> {
  return new Promise((_, reject) => {
    setTimeout(() => reject(new Error(`No frame was shown within ${ms} ms`)), ms).unref();
  });
}
