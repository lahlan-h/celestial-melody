import { createFrame } from "../frame";
import { STAR_COLOR, drawPlanet, drawRingGlint, drawStar, stars } from "../logo";
import type { Scene } from "../types";

// Dim enough to sit on a wall all evening without drawing the eye
const PLANET_BRIGHTNESS = 0.25;
const STAR_BRIGHTNESS = 0.25;
const STAR_BREATH_DEPTH = 0.15;
const GLINT_COLOR = 0x996c30;
const GLINT_INTERVAL_MS = 20_000;
const GLINT_MS = 1200;

/**
 * The logo at rest, for when nothing is playing: each star breathes at its own pace and a glint crosses
 * the ring now and then
 */
export const resting: Scene = {
  drawFrame(elapsedMs) {
    const frame = createFrame();
    const seconds = elapsedMs / 1000;

    drawPlanet(frame, PLANET_BRIGHTNESS);

    stars.forEach((star, starNumber) => {
      // A different pace and starting point for each star, so they never all brighten together
      const breath = Math.sin(seconds * (0.5 + starNumber * 0.13) + starNumber * 2);
      drawStar(frame, star, STAR_COLOR, STAR_BRIGHTNESS + STAR_BREATH_DEPTH * breath);
    });

    const sinceGlintMs = (elapsedMs % GLINT_INTERVAL_MS) - (GLINT_INTERVAL_MS - GLINT_MS);
    drawRingGlint(frame, sinceGlintMs / GLINT_MS, GLINT_COLOR);

    return frame;
  },
};
