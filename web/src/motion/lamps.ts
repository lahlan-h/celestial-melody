// The panel's picture as the animations handle it: one number for each LED, in the order a canvas keeps its pixels.
import { PANEL_SIZE } from "../display/previewStream";

export const LAMP_COUNT = PANEL_SIZE * PANEL_SIZE;
export const DARK = 0xff000000;

export const packLamp = (red: number, green: number, blue: number): number =>
  ((255 << 24) | (blue << 16) | (green << 8) | red) >>> 0;
export const readRed = (lamp: number): number => lamp & 255;
export const readGreen = (lamp: number): number => (lamp >> 8) & 255;
export const readBlue = (lamp: number): number => (lamp >> 16) & 255;

export const dimLamp = (lamp: number, share: number): number =>
  packLamp(readRed(lamp) * share, readGreen(lamp) * share, readBlue(lamp) * share);

export const readLevel = (lamp: number): number => Math.max(readRed(lamp), readGreen(lamp), readBlue(lamp));

/** Something that comes between the panel's frames and the picture of them for a moment. */
export interface LampEffect {
  /**
   * Draws one moment: from what the panel shows into what the page shows. "moving" asks for the next moment,
   * "still" keeps this one until the effect is turned round, and "over" gives the picture back.
   */
  draw: (live: Uint32Array, lamps: Uint32Array, now: number) => "moving" | "still" | "over";
  /** Draws over the lamps, on the panel's own 64 by 64. */
  decorate?: (pen: CanvasRenderingContext2D) => void;
}
