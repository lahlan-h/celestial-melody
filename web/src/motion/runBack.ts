// The sun's way back to where it is now, once somebody has looked ahead.
import { clamp } from "../clamp";
import { prefersReducedMotion } from "./reducedMotion";

const WAY_BACK_MS = 380;

/** Runs from 1 to 0, quickly at first, or is there at once with less motion. Returns the way to stop it. */
export const runBack = (onMove: (left: number) => void): (() => void) => {
  if (prefersReducedMotion()) {
    onMove(0);
    return () => {};
  }
  const began = performance.now();
  const step = (now: number) => {
    const left = (1 - clamp((now - began) / WAY_BACK_MS)) ** 3;
    onMove(left);
    if (left > 0) frame = requestAnimationFrame(step);
  };
  let frame = requestAnimationFrame(step);
  return () => cancelAnimationFrame(frame);
};
