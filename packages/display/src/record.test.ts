import assert from "node:assert/strict";
import { test } from "node:test";

import { createFrame, getPixel, setPixel } from "./frame";
import { drawRecord } from "./record";
import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const OUTLINE_COLOR = 0x404040;
const OFF = 0x000000;
const ALBUM_ART_COLOR = 0x112233;

/**
 * Returns album art that is one colour wherever isLit says, and unlit elsewhere
 */
const createAlbumArt = (isLit: (x: number, y: number) => boolean): Frame => {
  const albumArt = createFrame();

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      if (isLit(x, y)) setPixel(albumArt, x, y, ALBUM_ART_COLOR);
    }
  }

  return albumArt;
};

const plainAlbumArt = createAlbumArt(() => true);

test("the outermost pixels of the panel stay dark", () => {
  const record = drawRecord(plainAlbumArt, 0);

  for (let i = 0; i < WIDTH; i++) {
    assert.equal(getPixel(record, i, 0), OFF);
    assert.equal(getPixel(record, i, HEIGHT - 1), OFF);
    assert.equal(getPixel(record, 0, i), OFF);
    assert.equal(getPixel(record, WIDTH - 1, i), OFF);
  }
});

test("the record is outlined at its edge and around its spindle hole", () => {
  const record = drawRecord(plainAlbumArt, 0);

  assert.equal(getPixel(record, WIDTH / 2, 1), OUTLINE_COLOR);
  assert.equal(getPixel(record, WIDTH / 2, 2), ALBUM_ART_COLOR);
  assert.equal(getPixel(record, WIDTH / 2, HEIGHT / 2 - 3), OUTLINE_COLOR);
  assert.equal(getPixel(record, WIDTH / 2, HEIGHT / 2), OFF);
});

test("a quarter turn carries the album art clockwise", () => {
  // Lit only in its top half, so after a quarter turn clockwise it is lit only in its right half
  const topHalfAlbumArt = createAlbumArt((_x, y) => y < HEIGHT / 2);
  const record = drawRecord(topHalfAlbumArt, Math.PI / 2);

  assert.equal(getPixel(record, WIDTH - 10, HEIGHT / 2 + 5), ALBUM_ART_COLOR);
  assert.equal(getPixel(record, 10, HEIGHT / 2 + 5), OFF);
});

test("the record never reaches past the edge of the album art, at any angle", () => {
  const recordColors = new Set([OFF, OUTLINE_COLOR, ALBUM_ART_COLOR]);
  const stillRecord = drawRecord(plainAlbumArt, 0);

  for (let rotationRadians = 0; rotationRadians < 2 * Math.PI; rotationRadians += 0.1) {
    const record = drawRecord(plainAlbumArt, rotationRadians);

    for (let y = 0; y < HEIGHT; y++) {
      for (let x = 0; x < WIDTH; x++) {
        // Plain album art looks the same however it is turned, unless a pixel was read from outside it
        assert.ok(recordColors.has(getPixel(record, x, y)));
        assert.equal(getPixel(record, x, y), getPixel(stillRecord, x, y));
      }
    }
  }
});
