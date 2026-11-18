export { WIDTH, HEIGHT } from "./types";
export type { Frame, Display } from "./types";

export { drawQR } from "./qr";

export const toHexColor = (pixel: number): string => {
  return "#" + pixel.toString(16).padStart(6, "0");
};
