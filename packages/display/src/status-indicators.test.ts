import assert from "node:assert/strict";
import { test } from "node:test";

import { createFrame, getPixel, isSameFrame, setPixel } from "./frame";
import { STATUS_DOT_PIXELS, drawStatusIndicator, statusIndicators } from "./status-indicators";
import type { StatusName } from "./status-indicators";
import { WIDTH, HEIGHT } from "./types";

const OFF = 0x000000;
const PICTURE_COLOR = 0x123456;

const picture = createFrame();
for (let y = 0; y < HEIGHT; y++) for (let x = 0; x < WIDTH; x++) setPixel(picture, x, y, PICTURE_COLOR);

const isDotPixel = (x: number, y: number) =>
  STATUS_DOT_PIXELS.some((pixel) => pixel.x === x && pixel.y === y);

const litDotPixelCount = (statusName: StatusName, elapsedMs: number) => {
  const pictureWithStatus = drawStatusIndicator(picture, statusName, elapsedMs);
  return STATUS_DOT_PIXELS.filter(({ x, y }) => getPixel(pictureWithStatus, x, y) !== OFF).length;
};

test("the dot is the three by three pixels in the panel's top right corner", () => {
  assert.equal(STATUS_DOT_PIXELS.length, 9);
  for (const { x, y } of STATUS_DOT_PIXELS) assert.ok(x >= WIDTH - 3 && x < WIDTH && y >= 0 && y < 3);
});

test("a status is drawn over the corner and leaves the rest of the picture alone", () => {
  for (const statusName of Object.keys(statusIndicators) as StatusName[]) {
    const pictureWithStatus = drawStatusIndicator(picture, statusName, 0);

    for (let y = 0; y < HEIGHT; y++) {
      for (let x = 0; x < WIDTH; x++) {
        if (isDotPixel(x, y)) assert.notEqual(getPixel(pictureWithStatus, x, y), PICTURE_COLOR);
        else assert.equal(getPixel(pictureWithStatus, x, y), PICTURE_COLOR);
      }
    }
  }
});

test("drawing a status doesn't change the frame it was drawn over", () => {
  const untouchedPicture = picture.slice();
  drawStatusIndicator(picture, "updateFailed", 0);

  assert.ok(isSameFrame(picture, untouchedPicture));
});

test("the starting dot is blue, on for a second then off for a second", () => {
  const BOOT_DOT_BLUE = 0x0000ff;

  for (const { x, y } of STATUS_DOT_PIXELS) {
    assert.equal(getPixel(drawStatusIndicator(picture, "starting", 0), x, y), BOOT_DOT_BLUE);
    assert.equal(getPixel(drawStatusIndicator(picture, "starting", 999), x, y), BOOT_DOT_BLUE);
    assert.equal(getPixel(drawStatusIndicator(picture, "starting", 1000), x, y), OFF);
    assert.equal(getPixel(drawStatusIndicator(picture, "starting", 2000), x, y), BOOT_DOT_BLUE);
  }
});

test("the updating light circles the outside of the dot once a second", () => {
  const [, , , , centre] = STATUS_DOT_PIXELS;

  for (let elapsedMs = 0; elapsedMs < 2000; elapsedMs += 50) {
    assert.equal(litDotPixelCount("updating", elapsedMs), 3);
    assert.equal(getPixel(drawStatusIndicator(picture, "updating", elapsedMs), centre.x, centre.y), OFF);
  }

  const atStart = drawStatusIndicator(picture, "updating", 0);
  assert.ok(!isSameFrame(atStart, drawStatusIndicator(picture, "updating", 500)));
  assert.ok(isSameFrame(atStart, drawStatusIndicator(picture, "updating", 1000)));
});
