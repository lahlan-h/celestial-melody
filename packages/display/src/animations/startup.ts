import { addLight, createFrame } from "../frame";
import {
  PLANET_CENTRE,
  PLANET_COLOR,
  PLANET_RADIUS,
  RING_CENTRE,
  RING_HALF_LENGTH,
  RING_HALF_WIDTH,
  RING_TILT_RADIANS,
  STAR_COLOR,
  drawPlanet,
  drawRingGlint,
  drawStar,
  stars,
} from "../logo";
import { STATUS_DOT_PIXELS } from "../status-indicators";
import { WIDTH, HEIGHT } from "../types";
import type { Frame, Scene } from "../types";

const BOOT_DOT_COLOR = 0x0000ff;
const WHITE = 0xffffff;
const WARM = 0xffb450;

// The animation's beats, in milliseconds from its start. The Pi's boot dot (pi/boot_dot.py) is blinking in
// the panel's corner until the app starts, so the animation opens on that dot
const DOT_HOLD_MS = 300;
const BURST_MS = 700;
const SWIRL_START_MS = DOT_HOLD_MS + BURST_MS;
const SWIRL_MS = 2700;
const FLASH_START_MS = 3600;
const FLASH_MS = 600;
const PLANET_START_MS = 3700;
const PLANET_GROW_MS = 700;
const LOGO_FORM_START_MS = 3900;
const LOGO_FORM_MS = 700;
const SPARKS_START_MS = 4300;
const SPARK_INTERVAL_MS = 150;
const SPARK_FLIGHT_MS = 500;
const STAR_BLOOM_MS = 450;
const STAR_COOL_MS = 600;
const GLINT_START_MS = 5900;
const GLINT_MS = 800;
const FADE_OUT_START_MS = 7300;
const FADE_OUT_MS = 600;

export const STARTUP_ANIMATION_MS = FADE_OUT_START_MS + FADE_OUT_MS;

const DUST_COUNT = 80;
const DUST_TRAIL_LENGTH = 3;
// How far back along its path each step of a speck's trail is, as a fraction of the swirl
const DUST_TRAIL_SPACING = 0.012;
// Where in the swirl the dust starts to flatten from a disc into the tilted ring
const FLATTEN_START = 0.45;

const SPARK_TAIL_LENGTH = 10;
const SPARK_TAIL_SPACING = 0.035;

const PLANET_OUTLINE_POINTS = 120;

const DOT_CENTRE = STATUS_DOT_PIXELS[Math.floor(STATUS_DOT_PIXELS.length / 2)];

// The sparks fly to the stars nearest the top right first: d, c, b, a, e, f
const STARS_IN_LIGHTING_ORDER = [3, 2, 1, 0, 4, 5].map((star) => stars[star]);

const clamp = (value: number) => Math.min(1, Math.max(0, value));
const lerp = (from: number, to: number, amount: number) => from + (to - from) * amount;
const easeOut = (progress: number) => 1 - (1 - clamp(progress)) ** 3;
const easeInOut = (progress: number) => {
  const clamped = clamp(progress);
  return clamped < 0.5 ? 4 * clamped ** 3 : 1 - (-2 * clamped + 2) ** 3 / 2;
};
// Runs a little past 1 before settling on it, so whatever it scales lands with a bounce
const easeOutBack = (progress: number) => {
  const remaining = clamp(progress) - 1;
  return 1 + 2.7 * remaining ** 3 + 1.7 * remaining ** 2;
};

/**
 * Blends two colours, from all of the first at amount 0 to all of the second at amount 1
 */
const mixColors = (from: number, to: number, amount: number): number => {
  const mixChannel = (shift: number) =>
    Math.round(lerp((from >> shift) & 0xff, (to >> shift) & 0xff, clamp(amount))) << shift;

  return mixChannel(16) | mixChannel(8) | mixChannel(0);
};

interface Dust {
  startAngleRadians: number;
  startRadius: number;
  // Where on the ring the speck ends up, as a fraction of the way out to the ring's tip
  ringRadius: number;
  twinklePhase: number;
}

// Not Math.random(), so the dust and the animation are the same every time the display starts
let seed = 7;
const random = () => (seed = (seed * 16807) % 2147483647) / 2147483647;

const dust: Dust[] = Array.from({ length: DUST_COUNT }, () => ({
  startAngleRadians: random() * 2 * Math.PI,
  startRadius: 8 + random() * 36,
  ringRadius: 0.7 + random() * 0.3,
  twinklePhase: random() * 2 * Math.PI,
}));

const distancesFromPlanetCentre = Array.from({ length: WIDTH * HEIGHT }, (_, pixel) =>
  Math.hypot((pixel % WIDTH) - PLANET_CENTRE.x, Math.floor(pixel / WIDTH) - PLANET_CENTRE.y),
);

/**
 * Returns where a speck of dust is, swirlProgress of the way from its scattered start to its place on the
 * ring. It falls inwards and speeds up as it does, and its orbit flattens and tilts into the ring's
 */
const findDustPosition = (speck: Dust, swirlProgress: number) => {
  const radius = lerp(speck.startRadius, speck.ringRadius * RING_HALF_LENGTH, easeInOut(swirlProgress));
  const angleRadians = speck.startAngleRadians + (3 + 40 / speck.startRadius) * swirlProgress ** 2 * 2.2;
  const flattening = easeInOut((swirlProgress - FLATTEN_START) / (1 - FLATTEN_START));

  const alongRing = Math.cos(angleRadians) * radius;
  const ringFlatness = lerp(1, RING_HALF_WIDTH / RING_HALF_LENGTH, flattening);
  const acrossRing = Math.sin(angleRadians) * radius * ringFlatness;
  const tiltRadians = RING_TILT_RADIANS * flattening;

  return {
    x: RING_CENTRE.x + alongRing * Math.cos(tiltRadians) - acrossRing * Math.sin(tiltRadians),
    y: RING_CENTRE.y + alongRing * Math.sin(tiltRadians) + acrossRing * Math.cos(tiltRadians),
  };
};

/**
 * The boot dot turns white, then bursts into dust that swirls into the ring
 */
const drawDust = (frame: Frame, elapsedMs: number, fadeBrightness: number): void => {
  if (elapsedMs < DOT_HOLD_MS) {
    const dotColor = mixColors(BOOT_DOT_COLOR, WHITE, elapsedMs / DOT_HOLD_MS);
    for (const { x, y } of STATUS_DOT_PIXELS) addLight(frame, x, y, dotColor);
    return;
  }

  const burstProgress = easeOut((elapsedMs - DOT_HOLD_MS) / BURST_MS);
  const swirlProgress = clamp((elapsedMs - SWIRL_START_MS) / SWIRL_MS);

  for (const speck of dust) {
    const twinkle = 0.45 + 0.35 * Math.sin(elapsedMs / 200 + speck.twinklePhase);

    for (let trailStep = 0; trailStep < DUST_TRAIL_LENGTH; trailStep++) {
      const { x, y } = findDustPosition(speck, Math.max(0, swirlProgress - trailStep * DUST_TRAIL_SPACING));
      const color = mixColors(WHITE, STAR_COLOR, trailStep / (DUST_TRAIL_LENGTH - 1));

      addLight(
        frame,
        lerp(DOT_CENTRE.x, x, burstProgress),
        lerp(DOT_CENTRE.y, y, burstProgress),
        color,
        (twinkle * fadeBrightness) / (trailStep + 1),
      );
    }
  }
};

/**
 * A warm flash at the centre, and the planet's outline rings out from it
 */
const drawPlanetForming = (frame: Frame, elapsedMs: number, fadeBrightness: number): void => {
  const flashProgress = (elapsedMs - FLASH_START_MS) / FLASH_MS;

  if (flashProgress > 0 && flashProgress < 1) {
    const flashRadius = 4 + 14 * flashProgress;

    distancesFromPlanetCentre.forEach((distance, pixel) => {
      const brightness = (1 - distance / flashRadius) * (1 - flashProgress) * 1.2;
      addLight(frame, pixel % WIDTH, Math.floor(pixel / WIDTH), WARM, brightness);
    });
  }

  if (elapsedMs < PLANET_START_MS) return;

  const outlineRadius = PLANET_RADIUS * easeOutBack((elapsedMs - PLANET_START_MS) / PLANET_GROW_MS);

  for (let point = 0; point < PLANET_OUTLINE_POINTS; point++) {
    const angleRadians = (point / PLANET_OUTLINE_POINTS) * 2 * Math.PI;
    const x = PLANET_CENTRE.x + Math.cos(angleRadians) * outlineRadius;
    const y = PLANET_CENTRE.y + Math.sin(angleRadians) * outlineRadius;

    addLight(frame, x, y, PLANET_COLOR, 0.6 * fadeBrightness);
  }
};

/**
 * Six sparks fly out from the planet, and each blooms into a star where it lands
 */
const drawStars = (frame: Frame, elapsedMs: number): void => {
  STARS_IN_LIGHTING_ORDER.forEach((star, starNumber) => {
    const sinceLaunchMs = elapsedMs - SPARKS_START_MS - starNumber * SPARK_INTERVAL_MS;
    const sinceLandingMs = sinceLaunchMs - SPARK_FLIGHT_MS;

    if (sinceLaunchMs >= 0 && sinceLandingMs < 0) {
      const flightProgress = easeOut(sinceLaunchMs / SPARK_FLIGHT_MS);

      for (let tailStep = SPARK_TAIL_LENGTH; tailStep >= 0; tailStep--) {
        const tailProgress = Math.max(0, flightProgress - tailStep * SPARK_TAIL_SPACING);
        const color = mixColors(WARM, STAR_COLOR, tailStep / (SPARK_TAIL_LENGTH / 2));
        const brightness = (1 - tailStep / (SPARK_TAIL_LENGTH + 1)) ** 2;

        addLight(
          frame,
          lerp(PLANET_CENTRE.x, star.centreX, tailProgress),
          lerp(PLANET_CENTRE.y, star.centreY, tailProgress),
          color,
          brightness,
        );
      }
    }

    if (sinceLandingMs >= 0) {
      const color = mixColors(WHITE, STAR_COLOR, sinceLandingMs / STAR_COOL_MS);
      drawStar(frame, star, color, 1, easeOutBack(sinceLandingMs / STAR_BLOOM_MS));
    }
  });
};

/**
 * Stardust bursts from the boot dot, swirls into the planet's ring, and flings out the logo's stars
 */
export const startup: Scene = {
  drawFrame(elapsedMs) {
    const frame = createFrame();
    const logoFormed = clamp((elapsedMs - LOGO_FORM_START_MS) / LOGO_FORM_MS);

    if (logoFormed < 1) {
      drawDust(frame, elapsedMs, 1 - logoFormed);
      drawPlanetForming(frame, elapsedMs, 1 - logoFormed);
    }

    drawPlanet(frame, logoFormed);
    drawStars(frame, elapsedMs);
    drawRingGlint(frame, (elapsedMs - GLINT_START_MS) / GLINT_MS, WARM);

    const brightness = 1 - clamp((elapsedMs - FADE_OUT_START_MS) / FADE_OUT_MS);
    if (brightness < 1) frame.forEach((byte, offset) => (frame[offset] = byte * brightness));

    return frame;
  },
};
