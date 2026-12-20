import assert from "node:assert/strict";
import { test } from "node:test";

import { createFrame, getPixel, isSameFrame } from "../frame";
import { LOGO_ROWS, PLANET_COLOR, STAR_COLOR } from "../logo";
import { STATUS_DOT_PIXELS } from "../status-indicators";
import { WIDTH, HEIGHT } from "../types";
import type { Frame } from "../types";
import { animations } from "./index";
import { STARTUP_ANIMATION_MS } from "./startup";

const OFF = 0x000000;
const BOOT_DOT_COLOR = 0x0000ff;
const FRAME_MS = 33;
const FADE_OUT_MS = 600;

const logoColorAt = (x: number, y: number) => {
  if (LOGO_ROWS[y][x] === ".") return OFF;
  return LOGO_ROWS[y][x] === "#" ? PLANET_COLOR : STAR_COLOR;
};

const forEachPixel = (frame: Frame, check: (color: number, x: number, y: number) => void) => {
  for (let y = 0; y < HEIGHT; y++) for (let x = 0; x < WIDTH; x++) check(getPixel(frame, x, y), x, y);
};

test("the logo fills the panel", () => {
  assert.equal(LOGO_ROWS.length, HEIGHT);
  for (const row of LOGO_ROWS) assert.equal(row.length, WIDTH);
});

test("the startup animation opens on the boot dot and nothing else", () => {
  forEachPixel(animations.startup.drawFrame(0), (color, x, y) => {
    const isDotPixel = STATUS_DOT_PIXELS.some((pixel) => pixel.x === x && pixel.y === y);
    assert.equal(color, isDotPixel ? BOOT_DOT_COLOR : OFF);
  });
});

test("the startup animation settles on exactly the logo before it fades out", () => {
  const settledFrame = animations.startup.drawFrame(STARTUP_ANIMATION_MS - FADE_OUT_MS);

  forEachPixel(settledFrame, (color, x, y) => assert.equal(color, logoColorAt(x, y)));
});

test("the startup animation ends on a dark panel", () => {
  assert.ok(isSameFrame(animations.startup.drawFrame(STARTUP_ANIMATION_MS), createFrame()));
});

test("the startup animation is never dark before it ends", () => {
  for (let elapsedMs = 0; elapsedMs < STARTUP_ANIMATION_MS - FRAME_MS; elapsedMs += FRAME_MS) {
    assert.ok(!isSameFrame(animations.startup.drawFrame(elapsedMs), createFrame()), `dark at ${elapsedMs}ms`);
  }
});

test("the startup animation is the same every time it plays", () => {
  for (const elapsedMs of [500, 2000, 4000, 5000]) {
    assert.ok(isSameFrame(animations.startup.drawFrame(elapsedMs), animations.startup.drawFrame(elapsedMs)));
  }
});

test("the resting animation only ever lights the logo, and always lights all of it", () => {
  for (let elapsedMs = 0; elapsedMs < 60_000; elapsedMs += 250) {
    forEachPixel(animations.resting.drawFrame(elapsedMs), (color, x, y) => {
      assert.equal(color !== OFF, logoColorAt(x, y) !== OFF, `(${x}, ${y}) at ${elapsedMs}ms`);
    });
  }
});

test("the resting animation is dimmer than the logo at full brightness", () => {
  forEachPixel(animations.resting.drawFrame(0), (color) => {
    for (const shift of [16, 8, 0]) assert.ok(((color >> shift) & 0xff) < 0x80);
  });
});
