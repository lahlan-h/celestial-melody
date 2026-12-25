import type { Condition } from "../../api/types";
import { clamp } from "../../clamp";
import { fillDot, fillStar, fitCanvas, makeRandom } from "../../theme/drawing";
import { HOUR_MS, readHeight, readReach, toShare, type Outlook, type SunDay } from "./outlook";

/** How much of the width is left free at each end of the path. */
const INSET = 0.07;
/** The ground at the foot, which holds the hours. */
const GROUND_HEIGHT = 58;
/** Between the path at its lowest and the ground, and between its highest and the top. */
const FOOT_GAP = 26;
const HEAD_GAP = 48;

const NIGHT = ["#0B1222", "#1C2E47"] as const;
const DUSK = ["#28305F", "#B8674C"] as const;
const DAY = ["#2A7099", "#5C9FBE"] as const;
const OVERCAST = ["#33475A", "#5B7486"] as const;

/** How much of the blue and of the stars a kind of weather hides. */
const COVER: Record<Condition, number> = {
  clear: 0,
  "partly-cloudy": 0.3,
  cloudy: 0.8,
  fog: 0.9,
  drizzle: 0.9,
  rain: 1,
  "heavy-rain": 1,
  sleet: 1,
  snow: 0.9,
  thunderstorm: 1,
};

/** How many streaks of rain fall in the picture. */
const STREAKS: Partial<Record<Condition, number>> = {
  drizzle: 24,
  rain: 60,
  "heavy-rain": 110,
  sleet: 40,
  thunderstorm: 80,
};
const FLAKES: Partial<Record<Condition, number>> = { sleet: 30, snow: 70 };

type Shades = readonly [top: string, foot: string];

const mixColor = (from: string, to: string, share: number): string =>
  `#${[1, 3, 5]
    .map((at) => {
      const [low, high] = [from, to].map((color) => parseInt(color.slice(at, at + 2), 16)) as [number, number];
      return Math.round(low + (high - low) * share).toString(16).padStart(2, "0");
    })
    .join("")}`;

const mixShades = (from: Shades, to: Shades, share: number): Shades => [
  mixColor(from[0], to[0], share),
  mixColor(from[1], to[1], share),
];

/** The colours of the sky with the sun at a height. */
const shadeSky = (height: number, cover: number): Shades => {
  const clear =
    height < 0 ? mixShades(NIGHT, DUSK, clamp(1 + height / 0.15)) : mixShades(DUSK, DAY, clamp(height / 0.4));
  return mixShades(clear, OVERCAST, cover * clamp(height / 0.3));
};

/** Where on the width a share of the look ahead is, and the way back from there. Both are from 0 to 1. */
export const toAcross = (share: number): number => INSET + share * (1 - 2 * INSET);
export const fromAcross = (across: number): number => (across - INSET) / (1 - 2 * INSET);

export interface Scenery {
  outlook: Outlook;
  days: readonly SunDay[];
  moment: number;
  condition: Condition;
  /** Marks that the sun or the moon can be drawn along, to the left and to the right. */
  isBeckoning: boolean;
}

/** Where the sun or the moon stands at a moment, in a sky of the given size. */
export const placeMarker = (
  { outlook, days }: Pick<Scenery, "outlook" | "days">,
  moment: number,
  width: number,
  height: number,
): { x: number; y: number } => {
  const lowest = height - GROUND_HEIGHT - FOOT_GAP;
  // The moon goes over the night as the sun does over the day
  const rise = Math.abs(readHeight(days, moment)) / readReach(days);
  return { x: toAcross(toShare(outlook, moment)) * width, y: lowest - rise * (lowest - HEAD_GAP) };
};

/** Draws the sky at a moment, with the path to the end of the look ahead. The sun or the moon goes over it. */
export const drawSky = (canvas: HTMLCanvasElement, width: number, height: number, scenery: Scenery) => {
  const { outlook, days, moment, condition, isBeckoning } = scenery;
  const pen = fitCanvas(canvas, width, height);
  const ground = height - GROUND_HEIGHT;
  const sun = readHeight(days, moment);

  const sky = pen.createLinearGradient(0, 0, 0, ground);
  shadeSky(sun, COVER[condition]).forEach((shade, at) => sky.addColorStop(at, shade));
  pen.fillStyle = sky;
  pen.fillRect(0, 0, width, height);

  drawStars(pen, width, ground, clamp(-sun / 0.3) * (1 - COVER[condition]));

  pen.fillStyle = "#FFFFFF";
  for (let at = outlook.start; at <= outlook.end; at += HOUR_MS / 2) {
    const { x, y } = placeMarker(scenery, at, width, height);
    pen.globalAlpha = readHeight(days, at) > 0 ? 0.7 : 0.4;
    fillDot(pen, x, y, 1.3);
  }

  drawFall(pen, width, ground, condition);

  const { x, y } = placeMarker(scenery, moment, width, height);
  drawGlow(pen, x, y, sun > 0);
  if (isBeckoning) {
    if (moment > outlook.start) drawArrow(pen, x, y, -1);
    if (moment < outlook.end) drawArrow(pen, x, y, 1);
  }

  pen.globalAlpha = 1;
  pen.fillStyle = "rgb(8 14 24 / 62%)";
  pen.beginPath();
  pen.moveTo(0, ground);
  pen.quadraticCurveTo(width / 2, ground - 16, width, ground);
  pen.lineTo(width, height);
  pen.lineTo(0, height);
  pen.fill();
};

const drawStars = (pen: CanvasRenderingContext2D, width: number, ground: number, brightness: number) => {
  const random = makeRandom(5);
  for (let star = 0; star < 46; star++) {
    const x = random() * width;
    const y = random() * ground * 0.95;
    const isLarge = random() > 0.88;
    const size = random();
    pen.globalAlpha = brightness * (isLarge ? 0.75 : 0.2 + size * 0.4);
    pen.fillStyle = isLarge ? "#ADD8E6" : "#FFFFFF";
    if (isLarge) fillStar(pen, x, y, 4 + size * 3);
    else fillDot(pen, x, y, 0.9);
  }
};

const drawFall = (pen: CanvasRenderingContext2D, width: number, ground: number, condition: Condition) => {
  const random = makeRandom(11);
  pen.globalAlpha = 0.5;
  pen.strokeStyle = "#BFE0EE";
  pen.lineWidth = 1.5;
  pen.lineCap = "round";
  for (let streak = 0; streak < (STREAKS[condition] ?? 0); streak++) {
    const x = random() * width;
    const y = 14 + random() * (ground - 30);
    pen.beginPath();
    pen.moveTo(x, y);
    pen.lineTo(x - 3, y + 11);
    pen.stroke();
  }
  pen.globalAlpha = 0.7;
  pen.fillStyle = "#FFFFFF";
  for (let flake = 0; flake < (FLAKES[condition] ?? 0); flake++) {
    fillDot(pen, random() * width, 14 + random() * (ground - 30), 1.2 + random());
  }
};

const GLOW_REACH = 64;

const drawGlow = (pen: CanvasRenderingContext2D, x: number, y: number, isDay: boolean) => {
  const glow = pen.createRadialGradient(x, y, 8, x, y, GLOW_REACH);
  glow.addColorStop(0, isDay ? "rgb(255 214 120 / 60%)" : "rgb(173 216 230 / 40%)");
  glow.addColorStop(1, isDay ? "rgb(255 214 120 / 0%)" : "rgb(173 216 230 / 0%)");
  pen.globalAlpha = 1;
  pen.fillStyle = glow;
  pen.fillRect(x - GLOW_REACH, y - GLOW_REACH, 2 * GLOW_REACH, 2 * GLOW_REACH);
};

const drawArrow = (pen: CanvasRenderingContext2D, x: number, y: number, way: -1 | 1) => {
  const from = x + way * 30;
  pen.globalAlpha = 0.95;
  pen.strokeStyle = "#FFFFFF";
  pen.lineWidth = 2.4;
  pen.lineCap = "round";
  pen.lineJoin = "round";
  pen.beginPath();
  pen.moveTo(from, y - 6);
  pen.lineTo(from + way * 6, y);
  pen.lineTo(from, y + 6);
  pen.stroke();
};
