import jpeg from "jpeg-js";

import { BYTES_PER_PIXEL, createFrame } from "./frame";
import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

const JPEG_BYTES_PER_PIXEL = 4;

/**
 * Decodes a JPEG and scales it to fill the panel
 */
export const drawAlbumArt = (jpegBytes: Uint8Array): Frame => {
  const { width, height, data } = jpeg.decode(jpegBytes, { useTArray: true });

  const frame = createFrame();

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      const sourceX = Math.floor((x * width) / WIDTH);
      const sourceY = Math.floor((y * height) / HEIGHT);
      const sourceOffset = (sourceY * width + sourceX) * JPEG_BYTES_PER_PIXEL;
      const frameOffset = (y * WIDTH + x) * BYTES_PER_PIXEL;

      frame[frameOffset] = data[sourceOffset];
      frame[frameOffset + 1] = data[sourceOffset + 1];
      frame[frameOffset + 2] = data[sourceOffset + 2];
    }
  }

  return frame;
};
