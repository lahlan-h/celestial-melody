export { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";
export type { Frame, Display } from "./types";

export { drawQR } from "./qr";
export { drawAlbumArt } from "./album-art";
export { drawRecord } from "./record";
export { drawErrorDot } from "./error";
export { drawStartupAnimation, STARTUP_ANIMATION_MS } from "./startup-animation";

export const toHexColor = (pixel: number): string => {
  return "#" + pixel.toString(16).padStart(6, "0");
};

const BYTES_PER_PIXEL = 3;

/**
 * Packs a frame as a red, a green and a blue byte for each pixel, which is how an LED matrix driver takes
 * a whole frame at once
 */
export const toRgbBytes = (frame: Frame): Buffer => {
  const rgbBytes = Buffer.alloc(frame.length * BYTES_PER_PIXEL);

  frame.forEach((pixel, i) => {
    rgbBytes[i * BYTES_PER_PIXEL] = pixel >> 16;
    rgbBytes[i * BYTES_PER_PIXEL + 1] = (pixel >> 8) & 0xff;
    rgbBytes[i * BYTES_PER_PIXEL + 2] = pixel & 0xff;
  });

  return rgbBytes;
};
