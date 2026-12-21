// A second way to draw the spinning record, to compare the product's against. Each panel pixel is the
// average of many points spread across it, each looked up in the full size cover, so a detail that sits
// between pixels lights them in proportion. It is slow and only for tests: the measuring stick, not the fix.
import jpeg from "jpeg-js";

import { WIDTH, HEIGHT, createFrame } from "../../packages/display/src/index";
import type { Frame } from "../../packages/display/src/index";

// The same shape the product draws (packages/display/src/record.ts)
const RECORD_RADIUS = WIDTH / 2 - 1;
const OUTLINE_WIDTH = 1;
const SPINDLE_HOLE_RADIUS = 2;
const OUTLINE_LEVEL = 0x40;

const SAMPLES_PER_PIXEL_SIDE = 8;
const JPEG_BYTES_PER_PIXEL = 4;
const BYTES_PER_PIXEL = 3;

export interface Cover {
  width: number;
  height: number;
  data: Uint8Array;
}

export const decodeCover = (jpegBytes: Uint8Array): Cover => jpeg.decode(jpegBytes, { useTArray: true });

/**
 * Draws the record turned clockwise by rotationRadians, averaging the cover under each panel pixel
 */
export const drawReferenceRecord = (cover: Cover, rotationRadians: number): Frame => {
  const frame = createFrame();
  const cos = Math.cos(rotationRadians);
  const sin = Math.sin(rotationRadians);
  const samples = SAMPLES_PER_PIXEL_SIDE * SAMPLES_PER_PIXEL_SIDE;

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      let red = 0;
      let green = 0;
      let blue = 0;

      for (let sampleY = 0; sampleY < SAMPLES_PER_PIXEL_SIDE; sampleY++) {
        for (let sampleX = 0; sampleX < SAMPLES_PER_PIXEL_SIDE; sampleX++) {
          const fromCentreX = x + (sampleX + 0.5) / SAMPLES_PER_PIXEL_SIDE - WIDTH / 2;
          const fromCentreY = y + (sampleY + 0.5) / SAMPLES_PER_PIXEL_SIDE - HEIGHT / 2;
          const distanceFromCentre = Math.hypot(fromCentreX, fromCentreY);

          if (distanceFromCentre >= RECORD_RADIUS || distanceFromCentre < SPINDLE_HOLE_RADIUS) continue;

          const isOnOutline =
            distanceFromCentre >= RECORD_RADIUS - OUTLINE_WIDTH ||
            distanceFromCentre < SPINDLE_HOLE_RADIUS + OUTLINE_WIDTH;

          if (isOnOutline) {
            red += OUTLINE_LEVEL;
            green += OUTLINE_LEVEL;
            blue += OUTLINE_LEVEL;
            continue;
          }

          const coverX = Math.floor(((fromCentreX * cos + fromCentreY * sin) / WIDTH + 0.5) * cover.width);
          const coverY = Math.floor(((fromCentreY * cos - fromCentreX * sin) / HEIGHT + 0.5) * cover.height);
          const coverOffset = (coverY * cover.width + coverX) * JPEG_BYTES_PER_PIXEL;

          red += cover.data[coverOffset];
          green += cover.data[coverOffset + 1];
          blue += cover.data[coverOffset + 2];
        }
      }

      const frameOffset = (y * WIDTH + x) * BYTES_PER_PIXEL;
      frame[frameOffset] = red / samples;
      frame[frameOffset + 1] = green / samples;
      frame[frameOffset + 2] = blue / samples;
    }
  }

  return frame;
};
