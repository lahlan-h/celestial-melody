import { crc32, deflateSync } from "node:zlib";

export type Color = readonly [red: number, green: number, blue: number];
/** The colour at a point, with both coordinates from 0 to 1. */
export type Painting = (x: number, y: number) => Color;

const chunk = (type: string, data: Buffer): Buffer => {
  const content = Buffer.concat([Buffer.from(type, "latin1"), data]);
  const chunkBytes = Buffer.alloc(content.length + 8);
  chunkBytes.writeUInt32BE(data.length, 0);
  content.copy(chunkBytes, 4);
  chunkBytes.writeUInt32BE(crc32(content), content.length + 4);
  return chunkBytes;
};

const makePNG = (paint: Painting, width: number, height: number, extra: readonly Buffer[]): Buffer => {
  const rows = Buffer.alloc(height * (width * 3 + 1));
  let at = 0;
  for (let y = 0; y < height; y++) {
    rows[at++] = 0; // Each row begins with its filter: none
    for (let x = 0; x < width; x++) {
      for (const channel of paint((x + 0.5) / width, (y + 0.5) / height)) rows[at++] = channel;
    }
  }
  const header = Buffer.alloc(13);
  header.writeUInt32BE(width, 0);
  header.writeUInt32BE(height, 4);
  header.set([8, 2, 0, 0, 0], 8);
  return Buffer.concat([
    Buffer.from([0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a]),
    chunk("IHDR", header),
    ...extra,
    chunk("IDAT", deflateSync(rows)),
    chunk("IEND", Buffer.alloc(0)),
  ]);
};

/** Renders a painting as an RGB PNG. */
export const toPNG = (paint: Painting, width: number, height: number): Buffer => makePNG(paint, width, height, []);

/** The same with its black see-through, as the app sends LEDs that are off in a sign or a widget. */
export const toSeeThroughPNG = (paint: Painting, width: number, height: number): Buffer =>
  makePNG(paint, width, height, [chunk("tRNS", Buffer.alloc(6))]);

export const mix = (from: Color, to: Color, share: number): Color => [
  from[0] + (to[0] - from[0]) * share,
  from[1] + (to[1] - from[1]) * share,
  from[2] + (to[2] - from[2]) * share,
];

const SKIES: readonly (readonly [top: Color, horizon: Color, sun: Color])[] = [
  [[38, 92, 160], [246, 196, 142], [255, 240, 200]],
  [[24, 28, 74], [226, 104, 92], [255, 196, 120]],
  [[90, 160, 214], [214, 232, 240], [255, 255, 240]],
  [[12, 16, 44], [58, 72, 132], [236, 240, 255]],
];
const LANDS: readonly (readonly [far: Color, near: Color])[] = [
  [[92, 118, 128], [38, 74, 52]],
  [[104, 62, 96], [36, 24, 50]],
  [[118, 158, 136], [66, 110, 60]],
  [[36, 48, 86], [10, 16, 32]],
];

/** Paints a landscape that is different for every seed, standing in for a photo. */
export const paintLandscape = (seed: number): Painting => {
  const [top, horizon, sun] = SKIES[seed % SKIES.length]!;
  const [far, near] = LANDS[seed % LANDS.length]!;
  const sunX = 0.2 + ((seed * 0.37) % 0.6);
  const sunY = 0.24 + ((seed * 0.13) % 0.2);
  const ridge = (x: number, layer: number) =>
    0.5 + layer * 0.14 + 0.06 * Math.sin(x * (5 + layer * 2) + seed * 1.7 + layer) +
    0.03 * Math.sin(x * 13 + seed * 0.9 + layer * 4);

  return (x, y) => {
    for (let layer = 2; layer >= 0; layer--) if (y > ridge(x, layer)) return mix(far, near, layer / 2);
    const sky = mix(top, horizon, Math.min(1, y * 1.8));
    const glow = Math.max(0, 1 - Math.hypot(x - sunX, y - sunY) / 0.32);
    return Math.hypot(x - sunX, y - sunY) < 0.07 ? sun : mix(sky, sun, glow * glow * 0.6);
  };
};

/** Paints a record sleeve for the made-up track. */
export const paintCover: Painting = (x, y) => {
  const fromCentre = Math.hypot(x - 0.62, y - 0.4);
  if (fromCentre < 0.2) return [250, 214, 120];
  if (Math.abs(y - 0.4 - (x - 0.62) * -0.35) < 0.025 && fromCentre < 0.38) return [240, 240, 236];
  if (y > 0.72 + 0.05 * Math.sin(x * 9)) return [28, 44, 92];
  return mix([206, 74, 82], [86, 44, 116], (x + y) / 2);
};
