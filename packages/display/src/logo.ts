import { addLight, blendPixel } from "./frame";
import type { Frame } from "./types";

// The project logo at the panel's size, drawn from packages/web/assets/celestial-melody-icon-dark.png.
// # is the planet and its ring, each letter is one star (lettered clockwise from the left) and . is unlit
export const LOGO_ROWS = [
  "................................................................",
  "................................................................",
  "................................................................",
  "................................................................",
  ".................................................dd.............",
  ".................................................dd.............",
  "................................................dddd............",
  "...............................................dddddd...........",
  "..............................................dddddddd..........",
  ".....................b......................dddddddddddd........",
  "....................bbb.......................dddddddd..........",
  "....................bbb........................dddddd...........",
  "...........a.........b..........................dddd............",
  "...........a.....................................dd.....##......",
  "..........aaa...............................cc...dd..######.....",
  "..........aaaa.............................cccc...#########.....",
  ".........aaaaaa.............................cc..###########.....",
  "........aaaaaaaa..............#######.........####..######......",
  ".....aaaaaaaaaaaaa.........###.......###.....##.....######......",
  ".......aaaaaaaaa..........##............##.........######.......",
  "........aaaaaaa.........##...............##........#####........",
  "..........aaaa.........##..................#......#####.........",
  "..........aaa.........##....................#....#####..........",
  "...........aa.........##....................#...#####...........",
  "...........a.........##......................#######............",
  ".....................##......................######.............",
  "....................###.....................#####...............",
  "....................###....................#####................",
  "....................###...................#####.................",
  "....................###.................########................",
  "....................###................######..#................",
  "....................###...............#####....#................",
  "....................###.............######....##................",
  "....................###............######.....#.................",
  "....................####.........######.......#.................",
  "....................####........######........#.................",
  "..................##.####.....######.........#..................",
  ".................##..####....######..........#..................",
  "................##....###########...........#...................",
  "...............##......#########..........###...................",
  "..............##.......#######...........###....................",
  ".............###.....##########........####.....................",
  "............###....######################.......................",
  "...........##############..#############........................",
  "..........#############.......#######...........................",
  "..........###########...........................................",
  ".........##########.............................................",
  ".........########...............................................",
  ".........#####..................................................",
  "...........................f....................................",
  "..........................fff.......e...........................",
  "...........................f........e...........................",
  "...................................eee..........................",
  "..................................eeeee.........................",
  ".................................eeeeeee........................",
  "...............................eeeeeeeeeee......................",
  ".................................eeeeeee........................",
  "..................................eeeee.........................",
  "...................................eee..........................",
  "....................................ee..........................",
  "....................................e...........................",
  "................................................................",
  "................................................................",
  "................................................................",
];

const LOGO_PLANET = "#";
const LOGO_UNLIT = ".";

export const PLANET_COLOR = 0xffffff;
export const STAR_COLOR = 0xadd8e6;

interface LogoPixel {
  x: number;
  y: number;
}

interface Star {
  pixels: LogoPixel[];
  centreX: number;
  centreY: number;
  // How far the star's furthest pixel is from its centre
  radius: number;
}

const planetPixels: LogoPixel[] = [];
const starPixels = new Map<string, LogoPixel[]>();

LOGO_ROWS.forEach((row, y) => {
  [...row].forEach((symbol, x) => {
    if (symbol === LOGO_UNLIT) return;

    if (symbol === LOGO_PLANET) planetPixels.push({ x, y });
    else starPixels.set(symbol, [...(starPixels.get(symbol) ?? []), { x, y }]);
  });
});

const average = (values: number[]) => values.reduce((sum, value) => sum + value, 0) / values.length;

// The six stars, in the order they are lettered
export const stars: Star[] = [...starPixels.keys()].sort().map((letter) => {
  const pixels = starPixels.get(letter)!;
  const centreX = average(pixels.map(({ x }) => x));
  const centreY = average(pixels.map(({ y }) => y));
  const radius = Math.max(...pixels.map(({ x, y }) => Math.hypot(x - centreX, y - centreY)));

  return { pixels, centreX, centreY, radius };
});

// The ring runs from its bottom left tip to its top right tip, through the middle of the planet
const RING_BOTTOM_LEFT_TIP = { x: 9, y: 48 };
const RING_TOP_RIGHT_TIP = { x: 57, y: 14 };
const RING_LENGTH = Math.hypot(
  RING_TOP_RIGHT_TIP.x - RING_BOTTOM_LEFT_TIP.x,
  RING_TOP_RIGHT_TIP.y - RING_BOTTOM_LEFT_TIP.y,
);

export const RING_HALF_LENGTH = RING_LENGTH / 2;
export const RING_HALF_WIDTH = 5.5;
export const RING_TILT_RADIANS = Math.atan2(
  RING_TOP_RIGHT_TIP.y - RING_BOTTOM_LEFT_TIP.y,
  RING_TOP_RIGHT_TIP.x - RING_BOTTOM_LEFT_TIP.x,
);
export const RING_CENTRE = {
  x: (RING_BOTTOM_LEFT_TIP.x + RING_TOP_RIGHT_TIP.x) / 2,
  y: (RING_BOTTOM_LEFT_TIP.y + RING_TOP_RIGHT_TIP.y) / 2,
};
export const PLANET_CENTRE = { x: 33, y: 30 };
export const PLANET_RADIUS = 13;

// How far the glint's light reaches either side of it, as a fraction of the ring's length
const GLINT_REACH = 0.18;

/**
 * Lights the planet and its ring, at a brightness from 0 to 1
 */
export const drawPlanet = (frame: Frame, brightness: number): void => {
  for (const { x, y } of planetPixels) addLight(frame, x, y, PLANET_COLOR, brightness);
};

/**
 * Lights a star out from its centre: none of it at scale 0, all of it from scale 1
 */
export const drawStar = (frame: Frame, star: Star, color: number, brightness: number, scale = 1): void => {
  for (const { x, y } of star.pixels) {
    const isWithinScale = Math.hypot(x - star.centreX, y - star.centreY) <= scale * star.radius + 0.5;
    if (isWithinScale) addLight(frame, x, y, color, brightness);
  }
};

/**
 * Tints the ring with a glint, which crosses from just past one tip to just past the other as progress
 * goes from 0 to 1. Outside that it changes nothing
 */
export const drawRingGlint = (frame: Frame, progress: number, glintColor: number): void => {
  if (progress <= 0 || progress >= 1) return;

  const glintPosition = progress * (1 + 2 * GLINT_REACH) - GLINT_REACH;
  const cos = Math.cos(RING_TILT_RADIANS);
  const sin = Math.sin(RING_TILT_RADIANS);

  for (const { x, y } of planetPixels) {
    const positionAlongRing =
      ((x - RING_BOTTOM_LEFT_TIP.x) * cos + (y - RING_BOTTOM_LEFT_TIP.y) * sin) / RING_LENGTH;
    const glintStrength = 1 - Math.abs(positionAlongRing - glintPosition) / GLINT_REACH;

    blendPixel(frame, x, y, glintColor, glintStrength);
  }
};
