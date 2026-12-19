import assert from "node:assert/strict";
import { test } from "node:test";

import { drawRecord } from "./record";
import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const OUTLINE_COLOR = 0x404040;
const OFF = 0x000000;
const ALBUM_ART_COLOR = 0x112233;

const plainAlbumArt: Frame = new Array(WIDTH * HEIGHT).fill(ALBUM_ART_COLOR);
const pixelAt = (frame: Frame, x: number, y: number) => frame[y * WIDTH + x];

test("the outermost pixels of the panel stay dark", () => {
  const record = drawRecord(plainAlbumArt, 0);

  for (let i = 0; i < WIDTH; i++) {
    assert.equal(pixelAt(record, i, 0), OFF);
    assert.equal(pixelAt(record, i, HEIGHT - 1), OFF);
    assert.equal(pixelAt(record, 0, i), OFF);
    assert.equal(pixelAt(record, WIDTH - 1, i), OFF);
  }
});

test("the record is outlined at its edge and around its spindle hole", () => {
  const record = drawRecord(plainAlbumArt, 0);

  assert.equal(pixelAt(record, WIDTH / 2, 1), OUTLINE_COLOR);
  assert.equal(pixelAt(record, WIDTH / 2, 2), ALBUM_ART_COLOR);
  assert.equal(pixelAt(record, WIDTH / 2, HEIGHT / 2 - 3), OUTLINE_COLOR);
  assert.equal(pixelAt(record, WIDTH / 2, HEIGHT / 2), OFF);
});

test("a quarter turn carries the album art clockwise", () => {
  // Lit only in its top half, so after a quarter turn clockwise it is lit only in its right half
  const topHalfAlbumArt: Frame = plainAlbumArt.map((color, i) => (i < (WIDTH * HEIGHT) / 2 ? color : OFF));
  const record = drawRecord(topHalfAlbumArt, Math.PI / 2);

  assert.equal(pixelAt(record, WIDTH - 10, HEIGHT / 2 + 5), ALBUM_ART_COLOR);
  assert.equal(pixelAt(record, 10, HEIGHT / 2 + 5), OFF);
});

test("every pixel is a colour at any angle", () => {
  for (let rotationRadians = 0; rotationRadians < 2 * Math.PI; rotationRadians += 0.1) {
    for (const pixel of drawRecord(plainAlbumArt, rotationRadians)) assert.ok(Number.isInteger(pixel));
  }
});
