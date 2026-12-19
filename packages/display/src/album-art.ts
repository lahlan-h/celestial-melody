import jpeg from "jpeg-js";

import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const BYTES_PER_PIXEL = 4;

/**
 * Decodes a JPEG and scales it to fill the panel
 */
export const drawAlbumArt = (jpegBytes: Uint8Array): Frame => {
  const { width, height, data } = jpeg.decode(jpegBytes, { useTArray: true });

  const frame: Frame = new Array(WIDTH * HEIGHT);

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      const sourceX = Math.floor((x * width) / WIDTH);
      const sourceY = Math.floor((y * height) / HEIGHT);
      const offset = (sourceY * width + sourceX) * BYTES_PER_PIXEL;

      frame[y * WIDTH + x] = (data[offset] << 16) | (data[offset + 1] << 8) | data[offset + 2];
    }
  }

  return frame;
};
