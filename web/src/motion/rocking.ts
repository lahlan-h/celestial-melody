import { clamp } from "../clamp";
import { prefersReducedMotion } from "./reducedMotion";

/** How far the Moon's face leans of itself, in degrees. */
const REST_TILT = -20;
const MOST_ROCK = 26;

/**
 * Lets the Moon of the brightness slider rock on its axis as it is pushed along, and settle once it is let go.
 * The place is read, and the tilt told, once a frame while it moves.
 */
export const createRocking = (readPlace: () => number, onTilt: (degrees: number) => void) => {
  let tilt = 0;
  let spin = 0;
  let isHeld = false;
  let lastPlace = readPlace();
  let lastAt = 0;
  let frame = 0;

  const step = (now: number) => {
    const seconds = clamp((now - lastAt) / 1_000, 0.008, 0.033);
    lastAt = now;
    const place = readPlace();
    // In the hand it is braked more than on its own
    spin += (-130 * tilt - (isHeld ? 13 : 4.2) * spin) * Math.min(seconds, 0.02) - (place - lastPlace) * 7;
    lastPlace = place;
    tilt = clamp(tilt + spin * seconds, -MOST_ROCK, MOST_ROCK);
    const isMoving = isHeld || Math.abs(tilt) > 0.05 || Math.abs(spin) > 0.5;
    if (!isMoving) tilt = spin = 0;
    onTilt(REST_TILT + tilt);
    frame = isMoving ? requestAnimationFrame(step) : 0;
  };

  return {
    /** Call when the Moon was moved, taken in the hand or let go. */
    push: (isInHand: boolean) => {
      isHeld = isInHand;
      if (frame !== 0 || prefersReducedMotion()) return;
      lastAt = performance.now();
      frame = requestAnimationFrame(step);
    },
    stop: () => {
      cancelAnimationFrame(frame);
      frame = 0;
    },
  };
};

export { REST_TILT };
