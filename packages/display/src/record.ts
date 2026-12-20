import { BYTES_PER_PIXEL, createFrame, setPixel } from "./frame";
import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const DISPLAY_BORDER_WIDTH = 1;
const RECORD_RADIUS = WIDTH / 2 - DISPLAY_BORDER_WIDTH;
const OUTLINE_WIDTH = 1;
const SPINDLE_HOLE_RADIUS = 2;
const OUTLINE_COLOR = 0x404040;

interface AlbumArtPixel {
  frameOffset: number;
  fromCentreX: number;
  fromCentreY: number;
}

// The record's outline and which pixels show album art are the same in every frame, so they are worked out
// once here rather than 30 times a second
const outlinedRecord = createFrame();
const albumArtPixels: AlbumArtPixel[] = [];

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

    if (isOnOutline) setPixel(outlinedRecord, x, y, OUTLINE_COLOR);
    else albumArtPixels.push({ frameOffset: (y * WIDTH + x) * BYTES_PER_PIXEL, fromCentreX, fromCentreY });
  }
}

/**
 * Cuts album art into a record with an outlined edge and spindle hole, turned clockwise by rotationRadians
 */
export const drawRecord = (albumArt: Frame, rotationRadians: number): Frame => {
  const frame = outlinedRecord.slice();

  const cos = Math.cos(rotationRadians);
  const sin = Math.sin(rotationRadians);

  for (const { frameOffset, fromCentreX, fromCentreY } of albumArtPixels) {
    // Turning each panel pixel backwards finds the album art pixel that has spun round to it
    const albumArtX = Math.floor(fromCentreX * cos + fromCentreY * sin + WIDTH / 2);
    const albumArtY = Math.floor(fromCentreY * cos - fromCentreX * sin + HEIGHT / 2);
    const albumArtOffset = (albumArtY * WIDTH + albumArtX) * BYTES_PER_PIXEL;

    frame[frameOffset] = albumArt[albumArtOffset];
    frame[frameOffset + 1] = albumArt[albumArtOffset + 1];
    frame[frameOffset + 2] = albumArt[albumArtOffset + 2];
  }

  return frame;
};
