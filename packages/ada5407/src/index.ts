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
        // At the driver's 130ns a Pi Zero 2 W refreshes the panel at 110Hz, which visibly flickers. Halving
        // the pulses takes it to 205Hz. Dithering the dimmest colour bits is faster still, but then the
        // thread that refreshes the panel never sleeps, and the kernel's own work on that thread's core
        // is left waiting. With these pulses it is off the core for 8% of the time (docs/diagnosis.md)
        pwmLsbNanoseconds: 65,
        // A panel left to refresh as fast as it can was seen to dim and flicker; held to a fixed rate it
        // was steady. Measured on the Pi, 150Hz is a rate every refresh can keep to
        limitRefreshRateHz: 150,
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
