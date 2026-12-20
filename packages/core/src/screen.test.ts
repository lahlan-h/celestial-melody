import assert from "node:assert/strict";
import { beforeEach, mock, test } from "node:test";

import { WIDTH, createFrame, getPixel, isSameFrame, setPixel } from "@celestial-melody/display";
import type { Frame, Scene } from "@celestial-melody/display";
import { Screen } from "./screen";

const FRAME_MS = 34;
const OFF = 0x000000;
const AMBER = 0xff8c00;
const PICTURE_COLOR = 0x123456;
// The middle of the status dot, which a steady status lights and the circling "updating" light leaves dark
const DOT_CENTRE = { x: WIDTH - 2, y: 1 };

const picture = createFrame();
setPixel(picture, 10, 10, PICTURE_COLOR);
const stillPicture: Scene = { drawFrame: () => picture };

let framesSent: Frame[];
let screen: Screen;
let screenClockMs: number;

const newestFrame = () => framesSent.at(-1)!;
const dotCentreColor = () => getPixel(newestFrame(), DOT_CENTRE.x, DOT_CENTRE.y);

/**
 * Moves the clock the screen reads and the timers it runs on forward together
 */
const tick = (ms: number) => {
  screenClockMs += ms;
  mock.timers.tick(ms);
};

beforeEach(() => {
  mock.restoreAll();
  mock.timers.reset();
  mock.timers.enable({ apis: ["setInterval", "setTimeout"] });

  screenClockMs = 0;
  mock.method(performance, "now", () => screenClockMs);

  framesSent = [];
  screen = new Screen({ show: (frame) => framesSent.push(frame) });
});

test("nothing is sent to the panel until there is a scene to show", () => {
  tick(1_000);

  assert.equal(framesSent.length, 0);
});

test("a scene is asked for its picture with how long it has been showing", () => {
  const elapsedTimes: number[] = [];
  tick(5_000);

  screen.show({
    drawFrame(elapsedMs) {
      elapsedTimes.push(elapsedMs);
      return picture;
    },
  });
  // A frame at a time, as the mocked clock jumps to the end of a tick before any timer in it runs
  for (let frame = 0; frame < 30; frame++) tick(FRAME_MS);

  assert.equal(elapsedTimes.length, 30);
  assert.equal(elapsedTimes[0], FRAME_MS);
  assert.equal(elapsedTimes.at(-1), 30 * FRAME_MS);
});

test("an animation carries on from where it was when the Pi's date jumps forward", () => {
  const elapsedTimes: number[] = [];
  screen.show({
    drawFrame(elapsedMs) {
      elapsedTimes.push(elapsedMs);
      return picture;
    },
  });
  tick(FRAME_MS);

  const dateAfterJump = Date.now() + 44_000;
  mock.method(Date, "now", () => dateAfterJump);
  tick(FRAME_MS);

  assert.deepEqual(elapsedTimes, [FRAME_MS, 2 * FRAME_MS]);
});

test("a picture that hasn't changed isn't sent to the panel again", () => {
  screen.show(stillPicture);
  tick(1_000);

  assert.equal(framesSent.length, 1);
  assert.ok(isSameFrame(newestFrame(), picture));
});

test("a new scene takes the place of the old one", () => {
  screen.show(stillPicture);
  tick(FRAME_MS);
  screen.show({ drawFrame: () => createFrame() });
  tick(FRAME_MS);

  assert.equal(framesSent.length, 2);
  assert.ok(isSameFrame(newestFrame(), createFrame()));
});

test("the newest status is the one drawn, and hiding it brings back the one before", () => {
  screen.show(stillPicture);
  screen.showStatus("updating");
  tick(FRAME_MS);
  assert.equal(dotCentreColor(), OFF);
  assert.ok(!isSameFrame(newestFrame(), picture));

  screen.showStatus("connectionTrouble");
  tick(FRAME_MS);
  assert.equal(dotCentreColor(), AMBER);

  screen.hideStatus("connectionTrouble");
  tick(FRAME_MS);
  assert.equal(dotCentreColor(), OFF);
  assert.ok(!isSameFrame(newestFrame(), picture));

  screen.hideStatus("updating");
  tick(FRAME_MS);
  assert.ok(isSameFrame(newestFrame(), picture));
});

test("a status shown for a while hides itself", () => {
  screen.show(stillPicture);
  screen.showStatusFor("connectionTrouble", 5_000);

  tick(4_900);
  assert.equal(dotCentreColor(), AMBER);

  tick(200);
  assert.ok(isSameFrame(newestFrame(), picture));
});

test("turning off leaves the panel dark", () => {
  screen.show(stillPicture);
  tick(FRAME_MS);
  screen.turnOff();

  assert.ok(isSameFrame(newestFrame(), createFrame()));
});
