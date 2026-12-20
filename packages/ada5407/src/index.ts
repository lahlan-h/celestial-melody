import { LedMatrix, GpioMapping, RuntimeFlag, type LedMatrixInstance } from "rpi-led-matrix";

import { WIDTH, HEIGHT } from "@celestial-melody/display";
import type { Frame, Display } from "@celestial-melody/display";

class Matrix implements Display {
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
    // The driver takes a whole frame in one call, as the red, green and blue bytes a frame is already made
    // of. Setting each pixel instead is two calls into it per pixel, 8,192 a frame
    const rgbBytes = Buffer.from(frame.buffer, frame.byteOffset, frame.byteLength);
    this.driver.drawBuffer(rgbBytes, WIDTH, HEIGHT).sync();
  }
}

export default Matrix;
