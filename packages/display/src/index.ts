export { WIDTH, HEIGHT } from "./types";
export type { Frame, Scene, Display } from "./types";

export { createFrame, setPixel, getPixel, isSameFrame } from "./frame";
export { drawQR } from "./qr";
export { drawAlbumArt } from "./album-art";
export { drawRecord } from "./record";
export { drawStatusIndicator } from "./status-indicators";
export type { StatusName } from "./status-indicators";
export { animations } from "./animations";
export { STARTUP_ANIMATION_MS } from "./animations/startup";

export const toHexColor = (pixel: number): string => {
  return "#" + pixel.toString(16).padStart(6, "0");
};
