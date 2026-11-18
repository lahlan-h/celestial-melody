import { LedMatrix, GpioMapping, type LedMatrixInstance } from "rpi-led-matrix";

import { WIDTH, HEIGHT, toHexColor } from "@celestial-melody/display";
import type { Frame, Display } from "@celestial-melody/display";

class Matrix implements Display {
  private frame: Frame = new Array(WIDTH * HEIGHT).fill(0x000000);
  private driver: LedMatrixInstance;

  constructor() {
    this.driver = new LedMatrix(
      {
        ...LedMatrix.defaultMatrixOptions(),
        rows: HEIGHT,
        cols: WIDTH,
        hardwareMapping: GpioMapping.AdafruitHatPwm, // (ada3211 GPIO 4 and GPIO 18 are soldered together)
      },
      LedMatrix.defaultRuntimeOptions(),
    );
  }

  show(frame: Frame): void {
    this.frame = frame;
    for (let y = 0; y < HEIGHT; y++) {
      for (let x = 0; x < WIDTH; x++) {
        this.driver.fgColor(frame[y * WIDTH + x]).setPixel(x, y);
      }
    }
    this.driver.sync();
  }

  setBrightness(percent: number): void {
    this.driver.brightness(percent);
    this.show(this.frame);
  }
}

export default Matrix;
