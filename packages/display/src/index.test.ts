import assert from "node:assert/strict";
import { test } from "node:test";

import { toRgbBytes, WIDTH, HEIGHT } from "./index";
import type { Frame } from "./index";

test("a frame packs as red, green then blue for each pixel, a row at a time", () => {
  const frame: Frame = new Array(WIDTH * HEIGHT).fill(0x000000);
  const secondRow = WIDTH;
  frame[0] = 0x112233;
  frame[secondRow] = 0xff0080;
  frame[WIDTH * HEIGHT - 1] = 0xffffff;

  const rgbBytes = toRgbBytes(frame);

  assert.equal(rgbBytes.length, WIDTH * HEIGHT * 3);
  assert.deepEqual([...rgbBytes.subarray(0, 6)], [0x11, 0x22, 0x33, 0x00, 0x00, 0x00]);
  assert.deepEqual([...rgbBytes.subarray(secondRow * 3, secondRow * 3 + 3)], [0xff, 0x00, 0x80]);
  assert.deepEqual([...rgbBytes.subarray(-3)], [0xff, 0xff, 0xff]);
});
