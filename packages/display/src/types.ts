// Physical size of the ADA5407 panel
export const WIDTH = 64;
export const HEIGHT = 64;

// A red, a green and a blue byte for each pixel, a row at a time, which is how the panel's driver takes a
// whole frame. A byte written past 255 stays at 255, so light can be added to a pixel without it wrapping
export type Frame = Uint8ClampedArray;

/**
 * Something the panel can show. It is asked for its picture every frame, elapsedMs after it went on show
 */
export interface Scene {
  drawFrame(elapsedMs: number): Frame;
}

export interface Display {
  show(frame: Frame): void;
}
