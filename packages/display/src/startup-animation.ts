import { LOGO_ROWS, LOGO_PLANET, LOGO_UNLIT } from "./logo";
import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const PLANET_COLOR = 0xffffff;
const STAR_COLOR = 0xadd8e6;
const STAR_FLASH_COLOR = 0xffffff;
const OFF = 0x000000;

// The Pi's boot light (pi/boot_light.py) leaves this row of the logo lit in blue until the first frame is
// shown, so the animation starts from exactly that picture
export const BOOT_LIGHT_ROW = 32;
const BOOT_LIGHT_COLOR = 0x0000ff;

const BOOT_LIGHT_HOLD_MS = 400;
const UNFOLD_MS = 1300;
const STAR_INTERVAL_MS = 220;
const STAR_TWINKLE_MS = 600;
const GLINT_MS = 900;
const HOLD_MS = 900;
const FADE_OUT_MS = 500;

const STAR_COUNT = 6;
const UNFOLD_START_MS = BOOT_LIGHT_HOLD_MS;
const STARS_START_MS = UNFOLD_START_MS + UNFOLD_MS;
const GLINT_START_MS = STARS_START_MS + (STAR_COUNT - 1) * STAR_INTERVAL_MS + STAR_TWINKLE_MS;
const FADE_OUT_START_MS = GLINT_START_MS + GLINT_MS + HOLD_MS;

export const STARTUP_ANIMATION_MS = FADE_OUT_START_MS + FADE_OUT_MS;

// Rows behind the unfolding edge that are still cooling from the boot light's blue to white
const UNFOLD_EDGE_ROWS = 6;
const ROWS_TO_UNFOLD = Math.max(BOOT_LIGHT_ROW, HEIGHT - 1 - BOOT_LIGHT_ROW) + UNFOLD_EDGE_ROWS;

// The glint runs the length of the ring, from its bottom left tip to its top right tip
const GLINT_WIDTH = 0.18;
const RING_TILT_RADIANS = Math.atan2(14 - 48, 57 - 9);
const RING_LENGTH = Math.hypot(57 - 9, 14 - 48);

const clamp = (value: number) => Math.min(1, Math.max(0, value));
const easeOut = (progress: number) => 1 - (1 - progress) ** 3;

/**
 * Blends two colours, from all of the first at amount 0 to all of the second at amount 1
 */
const mixColors = (from: number, to: number, amount: number): number => {
  const mixChannel = (shift: number) => {
    const fromChannel = (from >> shift) & 0xff;
    const toChannel = (to >> shift) & 0xff;
    return Math.round(fromChannel + (toChannel - fromChannel) * amount) << shift;
  };

  return mixChannel(16) | mixChannel(8) | mixChannel(0);
};

/**
 * The planet and its ring open out from the boot light's row, then a glint runs along the ring
 */
const colorPlanet = (x: number, y: number, elapsedMs: number): number => {
  const rowsUnfolded = easeOut(clamp((elapsedMs - UNFOLD_START_MS) / UNFOLD_MS)) * ROWS_TO_UNFOLD;
  const rowsBehindEdge = rowsUnfolded - Math.abs(y - BOOT_LIGHT_ROW);
  if (rowsBehindEdge < 0) return OFF;

  const unfoldedColor = mixColors(BOOT_LIGHT_COLOR, PLANET_COLOR, clamp(rowsBehindEdge / UNFOLD_EDGE_ROWS));

  const positionAlongRing =
    ((x - 9) * Math.cos(RING_TILT_RADIANS) + (y - 48) * Math.sin(RING_TILT_RADIANS)) / RING_LENGTH;
  // The glint starts and ends off either tip of the ring, so it sweeps in and out of view
  const glintPosition = ((elapsedMs - GLINT_START_MS) / GLINT_MS) * (1 + 2 * GLINT_WIDTH) - GLINT_WIDTH;
  const glintStrength = clamp(1 - Math.abs(positionAlongRing - glintPosition) / GLINT_WIDTH);

  return mixColors(unfoldedColor, STAR_COLOR, glintStrength);
};

/**
 * Each star flashes on in turn and cools to its own colour
 */
const colorStar = (star: string, elapsedMs: number): number => {
  const starNumber = star.charCodeAt(0) - "a".charCodeAt(0);
  const twinkleProgress = (elapsedMs - STARS_START_MS - starNumber * STAR_INTERVAL_MS) / STAR_TWINKLE_MS;
  if (twinkleProgress < 0) return OFF;

  return mixColors(STAR_FLASH_COLOR, STAR_COLOR, easeOut(clamp(twinkleProgress)));
};

/**
 * Draws one frame of the logo coming to life, elapsedMs after the animation started
 */
export const drawStartupAnimation = (elapsedMs: number): Frame => {
  const frame: Frame = new Array(WIDTH * HEIGHT).fill(OFF);
  const brightness = 1 - clamp((elapsedMs - FADE_OUT_START_MS) / FADE_OUT_MS);

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      const symbol = LOGO_ROWS[y][x];
      if (symbol === LOGO_UNLIT) continue;

      const color = symbol === LOGO_PLANET ? colorPlanet(x, y, elapsedMs) : colorStar(symbol, elapsedMs);
      frame[y * WIDTH + x] = mixColors(OFF, color, brightness);
    }
  }

  return frame;
};
