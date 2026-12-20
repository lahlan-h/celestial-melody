import assert from "node:assert/strict";
import { test } from "node:test";

import { addLight, createFrame, getPixel, isSameFrame, setPixel } from "./frame";
import { WIDTH, HEIGHT } from "./types";

test("a frame holds red, green then blue for each pixel, a row at a time", () => {
  const frame = createFrame();
  setPixel(frame, 1, 0, 0x112233);
  setPixel(frame, 0, 1, 0x445566);
  setPixel(frame, WIDTH - 1, HEIGHT - 1, 0xaabbcc);

  assert.equal(frame.length, WIDTH * HEIGHT * 3);
  assert.deepEqual([...frame.subarray(3, 6)], [0x11, 0x22, 0x33]);
  assert.deepEqual([...frame.subarray(WIDTH * 3, WIDTH * 3 + 3)], [0x44, 0x55, 0x66]);
  assert.deepEqual([...frame.subarray(frame.length - 3)], [0xaa, 0xbb, 0xcc]);
});

test("a pixel reads back as the colour it was set to", () => {
  const frame = createFrame();
  setPixel(frame, 12, 34, 0xfedcba);

  assert.equal(getPixel(frame, 12, 34), 0xfedcba);
  assert.equal(getPixel(frame, 13, 34), 0x000000);
});

test("added light builds up and stops at full brightness", () => {
  const frame = createFrame();
  addLight(frame, 5, 5, 0x804000, 0.5);
  assert.equal(getPixel(frame, 5, 5), 0x402000);

  addLight(frame, 5, 5, 0xffffff);
  assert.equal(getPixel(frame, 5, 5), 0xffffff);
});

test("light that falls off the panel is dropped", () => {
  const frame = createFrame();
  addLight(frame, -1, 0, 0xffffff);
  addLight(frame, WIDTH, 0, 0xffffff);
  addLight(frame, 0, HEIGHT, 0xffffff);

  assert.ok(isSameFrame(frame, createFrame()));
});

test("frames are the same only when every pixel matches", () => {
  const frame = createFrame();
  const otherFrame = createFrame();
  assert.ok(isSameFrame(frame, otherFrame));

  setPixel(otherFrame, WIDTH - 1, HEIGHT - 1, 0x000001);
  assert.ok(!isSameFrame(frame, otherFrame));
});
