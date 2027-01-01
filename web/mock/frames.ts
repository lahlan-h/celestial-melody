import type { ClockColor, Layout, Widget } from "../src/api/types.ts";
import { countBooks } from "../src/pages/books/mock.ts";
import { image, Refusal, type Route } from "./http.ts";
import { mix, paintCover, paintLandscape, toPNG, toSeeThroughPNG, type Color, type Painting } from "./picture.ts";
import { displayTime, isCountdownOffered } from "./schedule.ts";
import { FORESTS } from "./settings.ts";
import { displayStatus, rotation } from "./status.ts";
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

interface Text {
  text: string;
  left: number;
  top: number;
  scale: number;
}

const measureText = (text: string, scale: number) =>
  [...text].reduce((sum, letter) => sum + (DIGITS[letter]![0]!.length + 1) * scale, -scale);

/** Whether a pixel belongs to a text of digits. */
const isInText = ({ text, left, top, scale }: Text, x: number, y: number): boolean => {
  let from = left;
  for (const letter of text) {
    const dot = DIGITS[letter]![Math.floor((y - top) / scale)]?.[Math.floor((x - from) / scale)];
    if (dot === "1") return true;
    from += (DIGITS[letter]![0]!.length + 1) * scale;
  }
  return false;
};

const PLANETS: readonly { orbit: number; radius: number; turnsPerMinute: number; color: Color }[] = [
  { orbit: 13, radius: 1.5, turnsPerMinute: 1.6, color: [230, 150, 90] },
  { orbit: 18, radius: 2, turnsPerMinute: 0.9, color: [120, 190, 255] },
  { orbit: 23, radius: 1.7, turnsPerMinute: 0.5, color: [240, 90, 60] },
  { orbit: 28, radius: 2.8, turnsPerMinute: 0.2, color: [250, 210, 140] },
];

/** Stands in for the galaxy: a gold core, and two arms that wind out of it and turn. */
const drawGalaxy = (x: number, y: number, now: number): Color => {
  const distance = Math.hypot(x - 31.5, y - 31.5);
  if (distance < 4) return [240, 200, 130];
  if (distance > 28) return BLACK;
  const winding = Math.atan2(y - 31.5, x - 31.5) - Math.log(distance) / 0.3 + (now / 60_000) * Math.PI * 2;
  return Math.cos(winding) ** 2 > 0.7 ? [70, 100, 160] : BLACK;
};

/** Stands in for the Planets screen: the time in the middle, and a dot in each corner that is in use, a red one for the countdown. */
const drawPlanets = (world: World, now: number): Pixels => {
  const { view, orbits, corners, christmas_countdown } = world.settings.settings.planets;
  const countdown = isCountdownOffered(world) ? christmas_countdown : "none";
  const time = displayTime(world).slice(11, 16);
  const text = { text: time, left: Math.floor((SIZE - measureText(time, 1)) / 2), top: 30, scale: 1 };
  const places = PLANETS.map(({ orbit, turnsPerMinute, ...planet }) => {
    const angle = (now / 60_000) * turnsPerMinute * Math.PI * 2;
    return { ...planet, x: 31.5 + orbit * Math.cos(angle), y: 31.5 + orbit * Math.sin(angle) };
  });
  return (x, y) => {
    if (isInText(text, x, y)) return [173, 216, 230];
    const corner = (y < 32 ? 0 : 2) + (x < 32 ? 0 : 1);
    const isInCorner = Math.min(x, 63 - x) < 5 && Math.min(y, 63 - y) < 5;
    if (isInCorner && countdown === `${y < 32 ? "top" : "bottom"}-${x < 32 ? "left" : "right"}`) return [230, 60, 50];
    if (isInCorner && corners[corner] !== "none") return [150, 170, 120];
    if (view === "galaxy") return drawGalaxy(x, y, now);
    const planet = places.find((place) => Math.hypot(x - place.x, y - place.y) <= place.radius);
    if (planet) return planet.color;
    const distance = Math.hypot(x - 31.5, y - 31.5);
    return orbits && PLANETS.some(({ orbit }) => Math.abs(distance - orbit) < 0.5) ? [28, 40, 56] : BLACK;
  };
};

/** Stands in for the Weather screen: the time under stars, and the Earth's curve below. */
const drawWeather = (world: World): Pixels => {
  const time = displayTime(world).slice(11, 16);
  const text = { text: time, left: Math.floor((SIZE - measureText(time, 2)) / 2), top: 12, scale: 2 };
  return (x, y) => {
    if (isInText(text, x, y)) return [255, 255, 255];
    const depth = Math.hypot(x - 31.5, y - 104) - 60;
    if (depth > 1.5) return drawStars(x, y);
    if (depth > 0) return [120, 190, 240];
    return Math.hypot((x - 36) / 1.5, y - 57) < 8 ? [150, 110, 60] : [20, 70, 130];
  };
};

const FOREST_LIGHTS: readonly (readonly [sky: Color, glow: Color])[] = [
  [[40, 92, 84], [250, 190, 90]],
  [[168, 104, 30], [214, 60, 255]],
  [[14, 26, 58], [70, 220, 210]],
  [[132, 124, 70], [240, 110, 150]],
  [[34, 30, 66], [255, 128, 16]],
  [[120, 62, 74], [255, 120, 220]],
];

/** Stands in for a forest: trunks before its sky, and glowing mushrooms on the ground. */
const drawForest = (background: string): Pixels => {
  const index = FORESTS.indexOf(background);
  const [sky, glow] = FOREST_LIGHTS[index]!;
  return (x, y) => {
    const ground = 50 + 3 * Math.sin(x / 9 + index);
    if (Math.hypot((x % 17) - 8, (y - ground) * 1.5) < 3.2 && y < ground) return glow;
    if (y > ground) return mix(BLACK, sky, 0.4);
    if ((x + index * 5) % 14 < 4) return mix(BLACK, sky, 0.25);
    return mix(sky, BLACK, y / 90);
  };
};

const CLOCK_COLORS: Record<ClockColor, Color> = {
  cream: [255, 232, 200],
  white: [255, 255, 255],
  gold: [255, 190, 40],
  ember: [255, 112, 32],
  leaf: [136, 240, 84],
  aqua: [72, 226, 232],
  rose: [255, 124, 158],
  lilac: [188, 156, 255],
};
const CLOCK_SCALES = { small: 1, medium: 2, large: 3 };
const CLOCK_MARGIN = 3;

/** Stands in for the Forest screen: the time where the owner wants it, and under it the day's number for the date. */
const drawForestClock = (world: World): Pixels => {
  const { forest } = world.settings.settings;
  const behind = drawForest(forest.background);
  if (!forest.clock_shown) return behind;

  const now = displayTime(world);
  const time = now.slice(11, forest.clock_seconds ? 19 : 16);
  // With its seconds the time is too wide for the largest figures
  const scale = Math.min(CLOCK_SCALES[forest.clock_size], forest.clock_seconds ? 2 : 3);
  const lines = forest.clock_date ? [time, now.slice(8, 10)] : [time];
  const place = (from: string, to: string, length: number) => {
    if (forest.clock_position.includes(from)) return CLOCK_MARGIN;
    if (forest.clock_position.includes(to)) return SIZE - CLOCK_MARGIN - length;
    return Math.floor((SIZE - length) / 2);
  };
  const lineHeight = 6 * scale;
  const top = place("top", "bottom", lines.length * lineHeight - scale);
  const texts = lines.map((text, index) => ({
    text,
    left: place("left", "right", measureText(text, scale)),
    top: top + index * lineHeight,
    scale,
  }));
  return (x, y) => (texts.some((text) => isInText(text, x, y)) ? CLOCK_COLORS[forest.clock_color] : behind(x, y));
};

const FLOWERS: readonly Color[] = [[196, 186, 230], [230, 214, 190], [150, 190, 220], [214, 160, 190]];

/** Stands in for a garden at night: a flower in the grass for every book, and a star above it. */
const drawGarden = (read: number): Pixels => (x, y) => {
  const book = (x * 7 + Math.floor(y / 4) * 13) % 47;
  if (y > 44) return x % 4 === 1 && y % 4 === 1 && book < read ? FLOWERS[book % 4]! : [10, 30, 26];
  if (Math.hypot(x - 50, y - 12) < 5) return [220, 220, 200];
  return x % 5 === 2 && y % 4 === 2 && book < read ? [170, 180, 220] : [8, 12, 30];
};

/** Stands in for the Garden screen: the time above the garden, and the number of books below it. */
const drawGardenScreen = (world: World): Pixels => {
  const { clock_shown, count_shown } = world.settings.settings.garden;
  const { read } = countBooks(world);
  const time = { text: displayTime(world).slice(11, 16), left: 3, top: 3, scale: 1 };
  const count = { text: String(read), left: 3, top: 56, scale: 1 };
  const behind = drawGarden(read);
  return (x, y) =>
    (clock_shown && isInText(time, x, y)) || (count_shown && isInText(count, x, y)) ? [230, 220, 200] : behind(x, y);
};

const isLayout = (name: string): name is Layout => ["planets", "weather", "forest", "garden", "photos", "now-playing"].includes(name);

/** Stands in for the screen a layout has now. */
const drawLayout = (world: World, layout: Layout, now: number): Pixels => {
  switch (layout) {
    case "planets":
      return drawPlanets(world, now);
    case "weather":
      return drawWeather(world);
    case "forest":
      return drawForestClock(world);
    case "garden":
      return drawGardenScreen(world);
    case "photos":
      return drawSlideshow(world, now);
    case "now-playing":
      return drawRecord(now * REVOLUTIONS_PER_MS * Math.PI * 2);
  }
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
  const { showing } = displayStatus(world);
  if (isLayout(showing)) return drawLayout(world, showing, now);
  switch (showing) {
    case "test":
      return (x, y) => [x * 4, y * 4, 128];
    case "special":
      return drawStars;
    case "off":
    case "setup":
      return () => BLACK;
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

// As in internal/scene/widgets.go, whose widgets stand in the top left corner of theirs
const WIDGET_WIDTH = 17;
const WIDGET_HEIGHT = 11;

const number = (text: string, left: number, color: Color): Pixels => {
  const placed = { text, left, top: 1, scale: 1 };
  return (x, y) => (isInText(placed, x, y) ? color : BLACK);
};
const halfSun = (color: Color): Pixels => (x, y) => (y < 6 && Math.hypot(x - 5, y - 6) < 5 ? color : BLACK);
const highFigures = number("24", 0, [250, 150, 70]);
const lowFigures = number("13", 9, [110, 170, 250]);

/** Stands in for what a corner can hold: a number, or a sun, a cloud or a moon. */
const WIDGETS: Record<Widget, Pixels> = {
  none: () => BLACK,
  date: number("22", 0, [255, 255, 255]),
  temperature: number("21", 0, [250, 190, 70]),
  weather: (x, y) => (Math.hypot((x - 5) / 1.6, y - 4) < 3 ? [170, 190, 210] : BLACK),
  "high-low": (x, y) => (x < 8 ? highFigures(x, y) : lowFigures(x, y)),
  sunrise: halfSun([255, 210, 90]),
  sunset: halfSun([240, 110, 60]),
  moon: (x, y) => (Math.hypot(x - 4, y - 4) < 4.4 && Math.hypot(x - 1, y - 4) > 4.4 ? [225, 230, 240] : BLACK),
  "books-read": number("7", 4, [214, 196, 240]),
  "books-target": number("58", 0, [214, 196, 240]),
  "books-left": number("5", 4, [214, 196, 240]),
};

const isWidget = (name: string): name is Widget => name in WIDGETS;

const toPainting = (pixels: Pixels, width: number, height: number): Painting =>
  (x, y) => pixels(Math.floor(x * width), Math.floor(y * height));

export const artRoutes: Route[] = [
  image("/api/art/screens/:layout", ({ world, params }) => {
    const layout = params.layout!;
    if (!isLayout(layout)) throw new Refusal(404, "The display has no such screen.");
    if (layout === "photos" && rotation(world).photos.length === 0) {
      throw new Refusal(404, "There are no photos to show.");
    }
    return { type: "image/png", bytes: toPNG(toPainting(drawLayout(world, layout, Date.now()), SIZE, SIZE), SIZE, SIZE) };
  }),
  image("/api/art/forests/:background", ({ params }) => {
    const background = params.background!;
    if (!FORESTS.includes(background)) throw new Refusal(404, "The display has no such forest.");
    return { type: "image/png", bytes: toPNG(toPainting(drawForest(background), SIZE, SIZE), SIZE, SIZE) };
  }),
  image("/api/art/gardens/:year", ({ world, params }) => {
    const { read } = countBooks(world, Number(params.year));
    return { type: "image/png", bytes: toPNG(toPainting(drawGarden(read), SIZE, SIZE), SIZE, SIZE) };
  }),
  image("/api/art/widgets/:widget", ({ params }) => {
    const widget = params.widget!;
    if (!isWidget(widget)) throw new Refusal(404, "The display has no such widget.");
    const painting = toPainting(WIDGETS[widget], WIDGET_WIDTH, WIDGET_HEIGHT);
    return { type: "image/png", bytes: toSeeThroughPNG(painting, WIDGET_WIDTH, WIDGET_HEIGHT) };
  }),
];
