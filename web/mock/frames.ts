import { displayStatus, displayTime, rotation } from "./status.ts";
import { mix, paintCover, paintLandscape, type Color, type Painting } from "./picture.ts";
import type { World } from "./world.ts";

const SIZE = 64;
const CROSSFADE_MS = 1_000;

// v0.2.3's record: a gap of one pixel all round, and an outline of one pixel at the edge and round the hole
const RECORD_RADIUS = SIZE / 2 - 1;
const SPINDLE_HOLE_RADIUS = 2;
const OUTLINE_WIDTH = 1;
const OUTLINE: Color = [0x40, 0x40, 0x40];
const REVOLUTIONS_PER_MS = 10 / 60_000;

const BLACK: Color = [0, 0, 0];

const DIGITS: Record<string, readonly string[]> = {
  "0": ["111", "101", "101", "101", "111"],
  "1": ["010", "110", "010", "010", "111"],
  "2": ["111", "001", "111", "100", "111"],
  "3": ["111", "001", "111", "001", "111"],
  "4": ["101", "101", "111", "001", "001"],
  "5": ["111", "100", "111", "001", "111"],
  "6": ["111", "100", "111", "101", "111"],
  "7": ["111", "001", "010", "010", "010"],
  "8": ["111", "101", "111", "101", "111"],
  "9": ["111", "101", "111", "001", "111"],
  ":": ["0", "1", "0", "1", "0"],
};

/** The pixel's colour, counted from the panel's top left corner. */
type Pixels = (x: number, y: number) => Color;

const fromPainting = (paint: Painting): Pixels => (x, y) => paint((x + 0.5) / SIZE, (y + 0.5) / SIZE);

const drawClock = (time: string, blink: boolean): Pixels => {
  const lit = new Set<number>();
  const scale = 3;
  const width = [...time].reduce((sum, letter) => sum + (DIGITS[letter]![0]!.length + 1) * scale, -scale);
  let left = Math.floor((SIZE - width) / 2);
  for (const letter of time) {
    const rows = DIGITS[letter]!;
    rows.forEach((row, y) =>
      [...row].forEach((dot, x) => {
        if (dot === "0" || (letter === ":" && blink)) return;
        for (let down = 0; down < scale; down++) {
          for (let across = 0; across < scale; across++) {
            lit.add((14 + y * scale + down) * SIZE + left + x * scale + across);
          }
        }
      }),
    );
    left += (rows[0]!.length + 1) * scale;
  }
  return (x, y) => {
    if (lit.has(y * SIZE + x)) return [173, 216, 230];
    if (Math.hypot(x - 31.5, y - 47) < 7) return [250, 190, 70];
    return BLACK;
  };
};

const drawRecord = (radians: number): Pixels => {
  const cos = Math.cos(radians);
  const sin = Math.sin(radians);
  return (x, y) => {
    const fromCentreX = x + 0.5 - SIZE / 2;
    const fromCentreY = y + 0.5 - SIZE / 2;
    const distance = Math.hypot(fromCentreX, fromCentreY);
    if (distance >= RECORD_RADIUS || distance < SPINDLE_HOLE_RADIUS) return BLACK;
    if (distance >= RECORD_RADIUS - OUTLINE_WIDTH || distance < SPINDLE_HOLE_RADIUS + OUTLINE_WIDTH) return OUTLINE;
    // Turning the panel's pixel backwards finds the point of the cover that has come round to it
    return paintCover(
      (fromCentreX * cos + fromCentreY * sin) / SIZE + 0.5,
      (fromCentreY * cos - fromCentreX * sin) / SIZE + 0.5,
    );
  };
};

const drawSlideshow = (world: World, now: number): Pixels => {
  const { photos, index } = rotation(world);
  const shownFor = now - world.slideshow.shownSince;
  const current = fromPainting(paintLandscape(photos[index]!.seed));
  if (shownFor >= CROSSFADE_MS) return current;
  const before = fromPainting(paintLandscape(photos[(index + photos.length - 1) % photos.length]!.seed));
  return (x, y) => mix(before(x, y), current(x, y), shownFor / CROSSFADE_MS);
};

/** Stands in for every piece for a special day. */
const drawStars: Pixels = (x, y) => ((x * 37 + y * 101) % 61 === 0 ? [200, 210, 255] : BLACK);

const choosePixels = (world: World, now: number): Pixels => {
  switch (displayStatus(world).showing) {
    case "photos":
    case "photos-info":
      return drawSlideshow(world, now);
    case "now-playing":
      return drawRecord(now * REVOLUTIONS_PER_MS * Math.PI * 2);
    case "test":
      return (x, y) => [x * 4, y * 4, 128];
    case "special":
      return drawStars;
    case "off":
      return () => BLACK;
    default:
      return drawClock(displayTime(world).slice(11, 16), Math.floor(now / 1_000) % 2 === 1);
  }
};

/** What the simulated panel shows now, as the preview sends it: 64 rows of 64 R G B pixels in base64. */
export const drawFrame = (world: World, now = Date.now()): string => {
  const pixels = choosePixels(world, now);
  const bytes = Buffer.alloc(SIZE * SIZE * 3);
  let at = 0;
  for (let y = 0; y < SIZE; y++) for (let x = 0; x < SIZE; x++) for (const channel of pixels(x, y)) bytes[at++] = channel;
  return bytes.toString("base64");
};
