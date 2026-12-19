import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const DISPLAY_BORDER_WIDTH = 1;
const RECORD_RADIUS = WIDTH / 2 - DISPLAY_BORDER_WIDTH;
const OUTLINE_WIDTH = 1;
const SPINDLE_HOLE_RADIUS = 2;
const OUTLINE_COLOR = 0xffffff;
const OFF = 0x000000;

/**
 * Cuts album art into a record with an outlined edge and spindle hole, turned clockwise by rotationRadians
 */
export const drawRecord = (albumArt: Frame, rotationRadians: number): Frame => {
  const frame: Frame = new Array(WIDTH * HEIGHT).fill(OFF);

  const cos = Math.cos(rotationRadians);
  const sin = Math.sin(rotationRadians);

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      // Measured from the middle of each pixel, as the panel's centre falls between four pixels
      const fromCentreX = x + 0.5 - WIDTH / 2;
      const fromCentreY = y + 0.5 - HEIGHT / 2;
      const distanceFromCentre = Math.hypot(fromCentreX, fromCentreY);

      const isOnRecord = distanceFromCentre < RECORD_RADIUS && distanceFromCentre >= SPINDLE_HOLE_RADIUS;
      if (!isOnRecord) continue;

      const isOnOutline =
        distanceFromCentre >= RECORD_RADIUS - OUTLINE_WIDTH ||
        distanceFromCentre < SPINDLE_HOLE_RADIUS + OUTLINE_WIDTH;

      if (isOnOutline) {
        frame[y * WIDTH + x] = OUTLINE_COLOR;
        continue;
      }

      // Turning each panel pixel backwards finds the album art pixel that has spun round to it
      const albumArtX = Math.floor(fromCentreX * cos + fromCentreY * sin + WIDTH / 2);
      const albumArtY = Math.floor(fromCentreY * cos - fromCentreX * sin + HEIGHT / 2);

      frame[y * WIDTH + x] = albumArt[albumArtY * WIDTH + albumArtX];
    }
  }

  return frame;
};
