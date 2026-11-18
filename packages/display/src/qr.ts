import QRCode from "qrcode";

import { WIDTH, HEIGHT } from "./types";
import type { Frame } from "./types";

// QR code constants
const QR_VERSION = 3;
const SCALE = 2;
const LIGHT = 0xffffff;
const DARK = 0x000000;

// QR is inverted (dark modules lit). A lit background was too bright for phones to scan.
// Quiet zone is under the 4-module spec, but the panel's dark bezel extends it, so the
// code uses the extra space to stay at scale 2.

export const drawQR = (text: string): Frame => {
  const { size, data } = QRCode.create(text, { version: QR_VERSION, errorCorrectionLevel: "Q" }).modules;

  const margin = Math.floor((WIDTH - size * SCALE) / 2);
  const frame: Frame = new Array(WIDTH * HEIGHT).fill(DARK);

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      const moduleX = Math.floor((x - margin) / SCALE);
      const moduleY = Math.floor((y - margin) / SCALE);

      const isInsideQR = moduleX >= 0 && moduleX < size && moduleY >= 0 && moduleY < size;

      if (isInsideQR && data[moduleY * size + moduleX] === 1) frame[y * WIDTH + x] = LIGHT;
    }
  }

  return frame;
};
