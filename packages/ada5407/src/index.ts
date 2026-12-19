import { LedMatrix, GpioMapping, RuntimeFlag, type LedMatrixInstance } from "rpi-led-matrix";

import { WIDTH, HEIGHT, toRgbBytes } from "@celestial-melody/display";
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
        // Without dithering a Pi Zero 2 W refreshes the panel at 110Hz, which visibly flickers. Showing
        // the two dimmest colour bits on alternate refreshes takes it to 350Hz
        pwmDitherBits: 2,
        // A refresh that runs late keeps the LEDs lit for longer, so uneven refreshes show as the whole
        // panel shimmering. Measured on the Pi, 200Hz is a rate every refresh can keep to
        limitRefreshRateHz: 200,
      },
      {
        ...LedMatrix.defaultRuntimeOptions(),
        // The driver would otherwise switch the process to the daemon user, which NetworkManager
        // doesn't let change Wi-Fi and which can't write the device's config
        dropPrivileges: RuntimeFlag.Off,
      },
    );
  }

  show(frame: Frame): void {
    this.frame = frame;
    // The driver takes the whole frame in one call. Setting each pixel is two calls into it per pixel,
    // 8,192 a frame, which is a lot of a Pi Zero 2 W's time at 30 frames a second
    this.driver.drawBuffer(toRgbBytes(frame), WIDTH, HEIGHT).sync();
  }

  setBrightness(percent: number): void {
    this.driver.brightness(percent);
    this.show(this.frame);
  }

  getFrame(): Frame {
    return this.frame;
  }
}

export default Matrix;
