import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

export const BYTES_PER_PIXEL = 3;

/**
 * Returns a frame with every pixel unlit
 */
export const createFrame = (): Frame => new Uint8ClampedArray(WIDTH * HEIGHT * BYTES_PER_PIXEL);

/**
 * Sets one pixel to a 0xRRGGBB colour
 */
export const setPixel = (frame: Frame, x: number, y: number, color: number): void => {
  const offset = (y * WIDTH + x) * BYTES_PER_PIXEL;

  frame[offset] = color >> 16;
  frame[offset + 1] = (color >> 8) & 0xff;
  frame[offset + 2] = color & 0xff;
};

/**
 * Returns one pixel as a 0xRRGGBB colour
 */
export const getPixel = (frame: Frame, x: number, y: number): number => {
  const offset = (y * WIDTH + x) * BYTES_PER_PIXEL;

  return (frame[offset] << 16) | (frame[offset + 1] << 8) | frame[offset + 2];
};

/**
 * Adds a colour's light to whatever the nearest pixel already shows, at a brightness from 0 to 1. Light
 * that falls off the panel is dropped, so a drawing can start or end out of view
 */
export const addLight = (frame: Frame, x: number, y: number, color: number, brightness = 1): void => {
  const column = Math.round(x);
  const row = Math.round(y);
  if (column < 0 || column >= WIDTH || row < 0 || row >= HEIGHT || brightness <= 0) return;

  const offset = (row * WIDTH + column) * BYTES_PER_PIXEL;

  frame[offset] += (color >> 16) * brightness;
  frame[offset + 1] += ((color >> 8) & 0xff) * brightness;
  frame[offset + 2] += (color & 0xff) * brightness;
};

/**
 * Blends a pixel towards a colour: untouched at amount 0, wholly that colour from amount 1
 */
export const blendPixel = (frame: Frame, x: number, y: number, color: number, amount: number): void => {
  if (amount <= 0) return;

  const offset = (y * WIDTH + x) * BYTES_PER_PIXEL;
  const blend = (from: number, to: number) => from + (to - from) * Math.min(1, amount);

  frame[offset] = blend(frame[offset], color >> 16);
  frame[offset + 1] = blend(frame[offset + 1], (color >> 8) & 0xff);
  frame[offset + 2] = blend(frame[offset + 2], color & 0xff);
};

/**
 * Returns whether two frames show the same picture
 */
export const isSameFrame = (frame: Frame, otherFrame: Frame): boolean => {
  for (let offset = 0; offset < frame.length; offset++) {
    if (frame[offset] !== otherFrame[offset]) return false;
  }

  return true;
};
