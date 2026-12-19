export { WIDTH, HEIGHT } from "./types";
export type { Frame, Display } from "./types";

export { drawQR } from "./qr";
export { drawAlbumArt } from "./album-art";
export { drawRecord } from "./record";
export { drawErrorDot } from "./error";
export { drawStartupAnimation, STARTUP_ANIMATION_MS } from "./startup-animation";

export const toHexColor = (pixel: number): string => {
  return "#" + pixel.toString(16).padStart(6, "0");
};
