// Physical size of the ADA5407 panel
export const WIDTH = 64;
export const HEIGHT = 64;

// One 0xRRGGBB per pixel
export type Frame = number[];

export interface Display {
  show(frame: Frame): void;
  getFrame(): Frame;
  setBrightness(percent: number): void;
}
