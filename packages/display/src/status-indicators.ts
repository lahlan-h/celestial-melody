import { addLight, setPixel } from "./frame";
import { WIDTH } from "./types";
import type { Frame } from "./types";

const DOT_SIZE = 3;
const OFF = 0x000000;

// The dot's nine pixels in the panel's top right corner, a row at a time. The Pi's boot dot
// (pi/boot_dot.py) blinks these same pixels before the app starts
export const STATUS_DOT_PIXELS = Array.from({ length: DOT_SIZE * DOT_SIZE }, (_, pixel) => ({
  x: WIDTH - DOT_SIZE + (pixel % DOT_SIZE),
  y: Math.floor(pixel / DOT_SIZE),
}));

// How bright each of the dot's nine pixels is at a moment, from 0 to 1
type Pattern = (elapsedMs: number) => number[];

interface StatusIndicator {
  color: number;
  pattern: Pattern;
}

const ALL_LIT: number[] = new Array(STATUS_DOT_PIXELS.length).fill(1);
const ALL_UNLIT: number[] = new Array(STATUS_DOT_PIXELS.length).fill(0);

const steady: Pattern = () => ALL_LIT;

const blink =
  (onAndOffMs: number): Pattern =>
  (elapsedMs) =>
    Math.floor(elapsedMs / onAndOffMs) % 2 === 0 ? ALL_LIT : ALL_UNLIT;

// The dot's eight outer pixels, clockwise from its top left
const OUTER_PIXELS = [0, 1, 2, 5, 8, 7, 6, 3];
const CIRCLE_MS = 1000;
// The light going round the dot, from its head to the end of its tail
const CIRCLING_LIGHT = [1, 0.45, 0.15];

const circling: Pattern = (elapsedMs) => {
  const head = Math.floor((elapsedMs / CIRCLE_MS) * OUTER_PIXELS.length);
  const brightnesses = [...ALL_UNLIT];

  CIRCLING_LIGHT.forEach((brightness, pixelsBehindHead) => {
    const outerPixel = (head - pixelsBehindHead + OUTER_PIXELS.length) % OUTER_PIXELS.length;
    brightnesses[OUTER_PIXELS[outerPixel]] = brightness;
  });

  return brightnesses;
};

// Every status the display can show in its corner. A new one is a line here
export const statusIndicators = {
  starting: { color: 0x0000ff, pattern: blink(1000) },
  updating: { color: 0x4682ff, pattern: circling },
  updated: { color: 0x00dc5a, pattern: steady },
  updateFailed: { color: 0xff0000, pattern: steady },
  connectionTrouble: { color: 0xff8c00, pattern: steady },
  wifiDetailsWrong: { color: 0xff0000, pattern: blink(500) },
} satisfies Record<string, StatusIndicator>;

export type StatusName = keyof typeof statusIndicators;

/**
 * Returns a copy of a frame with a status indicator over its top right corner, elapsedMs after the status
 * began
 */
export const drawStatusIndicator = (frame: Frame, statusName: StatusName, elapsedMs: number): Frame => {
  const { color, pattern } = statusIndicators[statusName];
  const frameWithStatus = frame.slice();

  pattern(elapsedMs).forEach((brightness, pixel) => {
    const { x, y } = STATUS_DOT_PIXELS[pixel];

    setPixel(frameWithStatus, x, y, OFF);
    addLight(frameWithStatus, x, y, color, brightness);
  });

  return frameWithStatus;
};
