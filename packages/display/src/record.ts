import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const RECORD_RADIUS = WIDTH / 2;
const SPINDLE_HOLE_RADIUS = 2;
const OFF = 0x000000;

/**
 * Cuts the album art into a record and turns it clockwise by rotationRadians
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

      // Turning each panel pixel backwards finds the album art pixel that has spun round to it
      const albumArtX = Math.floor(fromCentreX * cos + fromCentreY * sin + WIDTH / 2);
      const albumArtY = Math.floor(fromCentreY * cos - fromCentreX * sin + HEIGHT / 2);

      frame[y * WIDTH + x] = albumArt[albumArtY * WIDTH + albumArtX];
    }
  }

  return frame;
};
