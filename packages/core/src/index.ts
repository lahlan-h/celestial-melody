import "dotenv/config";

import { drawQR } from "@celestial-melody/display";

import { setTimeout as delay } from "node:timers/promises"; // for testing only

const { default: Matrix } =
  process.env.MATRIX_MIMIC === "true"
    ? await import("@celestial-melody/ada5407-mimic")
    : await import("@celestial-melody/ada5407");

const matrix = new Matrix();

const qrCodeOne = drawQR("https://www.apple.com/au/");
const qrCodeTwo = drawQR("https://www.apple.com/au/shop/");

matrix.setBrightness(100);

while (true) {
  matrix.show(qrCodeOne);
  await delay(2000);

  matrix.show(qrCodeTwo);
  await delay(2000);
}
