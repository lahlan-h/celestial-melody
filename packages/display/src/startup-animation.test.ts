import assert from "node:assert/strict";
import { test } from "node:test";

import { LOGO_ROWS, LOGO_PLANET, LOGO_UNLIT } from "./logo";
import { drawStartupAnimation, BOOT_LIGHT_ROW, STARTUP_ANIMATION_MS } from "./startup-animation";
import { WIDTH, HEIGHT } from "./types";

const BOOT_LIGHT_COLOR = 0x0000ff;
const OFF = 0x000000;

const litPixelCount = (elapsedMs: number) =>
  drawStartupAnimation(elapsedMs).filter((pixel) => pixel !== OFF).length;

test("the logo fills the panel", () => {
  assert.equal(LOGO_ROWS.length, HEIGHT);
  for (const row of LOGO_ROWS) assert.equal(row.length, WIDTH);
});

test("the animation starts as the row the boot light leaves lit", () => {
  const firstFrame = drawStartupAnimation(0);

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      const isBootLightPixel = y === BOOT_LIGHT_ROW && LOGO_ROWS[y][x] === LOGO_PLANET;
      assert.equal(firstFrame[y * WIDTH + x], isBootLightPixel ? BOOT_LIGHT_COLOR : OFF);
    }
  }
});

test("the whole logo is lit before the animation fades out", () => {
  const logoPixelCount = LOGO_ROWS.join("").replaceAll(LOGO_UNLIT, "").length;

  assert.equal(litPixelCount(STARTUP_ANIMATION_MS - 600), logoPixelCount);
});

test("the logo opens out and never closes back up", () => {
  let previousLitPixelCount = 0;

  for (let elapsedMs = 0; elapsedMs <= STARTUP_ANIMATION_MS - 600; elapsedMs += 100) {
    assert.ok(litPixelCount(elapsedMs) >= previousLitPixelCount);
    previousLitPixelCount = litPixelCount(elapsedMs);
  }
});

test("the animation ends on a dark panel", () => {
  assert.equal(litPixelCount(STARTUP_ANIMATION_MS), 0);
});

test("every frame is a full frame of colours", () => {
  for (let elapsedMs = 0; elapsedMs <= STARTUP_ANIMATION_MS; elapsedMs += 33) {
    const frame = drawStartupAnimation(elapsedMs);

    assert.equal(frame.length, WIDTH * HEIGHT);
    for (const pixel of frame) assert.ok(Number.isInteger(pixel) && pixel >= 0x000000 && pixel <= 0xffffff);
  }
});
