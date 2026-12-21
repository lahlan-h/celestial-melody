// Writes a page that plays the record as the product draws it beside the reference drawing, each frame
// shown for exactly its share of time, so the two can be judged by eye on the laptop. The mimic can't be
// used for that: it writes only every other frame to the terminal (see mimic-timing.tsx).
//   npx tsx diagnostics/laptop/make-record-viewer.ts && open diagnostics/results/record-viewer.html
import { execFileSync } from "node:child_process";
import { readFileSync, rmSync, writeFileSync } from "node:fs";

import { WIDTH, HEIGHT, drawAlbumArt, drawRecord } from "../../packages/display/src/index";
import type { Frame } from "../../packages/display/src/index";
import { decodeCover, drawReferenceRecord } from "./reference-record";

const RECORD_REVOLUTIONS_PER_MINUTE = 10;
const SECONDS_PER_REVOLUTION = 60 / RECORD_REVOLUTIONS_PER_MINUTE;
const SHEET_COLUMNS = 20;
const BYTES_PER_PIXEL = 3;

const jpegBytes = readFileSync("diagnostics/assets/test-cover.jpg");
const albumArt = drawAlbumArt(jpegBytes);
const cover = decodeCover(jpegBytes);

/**
 * Draws one revolution and returns it as a PNG of every frame side by side, in base64
 */
const drawRevolution = (framesPerSecond: number, drawFrame: (rotationRadians: number) => Frame) => {
  const frameCount = SECONDS_PER_REVOLUTION * framesPerSecond;
  const sheetRows = Math.ceil(frameCount / SHEET_COLUMNS);
  const sheetWidth = SHEET_COLUMNS * WIDTH;
  const sheet = new Uint8Array(sheetWidth * sheetRows * HEIGHT * BYTES_PER_PIXEL);

  for (let frameNumber = 0; frameNumber < frameCount; frameNumber++) {
    const frame = drawFrame((frameNumber / frameCount) * 2 * Math.PI);
    const left = (frameNumber % SHEET_COLUMNS) * WIDTH;
    const top = Math.floor(frameNumber / SHEET_COLUMNS) * HEIGHT;

    for (let y = 0; y < HEIGHT; y++) {
      const row = frame.subarray(y * WIDTH * BYTES_PER_PIXEL, (y + 1) * WIDTH * BYTES_PER_PIXEL);
      sheet.set(row, ((top + y) * sheetWidth + left) * BYTES_PER_PIXEL);
    }
  }

  const rawPath = "diagnostics/results/sheet.rgb";
  const pngPath = "diagnostics/results/sheet.png";
  writeFileSync(rawPath, sheet);
  execFileSync("ffmpeg", [
    "-y", "-loglevel", "error", "-f", "rawvideo", "-pixel_format", "rgb24",
    "-video_size", `${sheetWidth}x${sheetRows * HEIGHT}`, "-i", rawPath, pngPath,
  ]);
  const png = readFileSync(pngPath).toString("base64");
  rmSync(rawPath);
  rmSync(pngPath);

  return { framesPerSecond, frameCount, png };
};

const records = [
  { title: "As the product draws it", note: "30 frames a second, nearest pixel", ...drawRevolution(30, (rotation) => drawRecord(albumArt, rotation)) },
  { title: "Reference drawing", note: "30 frames a second, each pixel averaged", ...drawRevolution(30, (rotation) => drawReferenceRecord(cover, rotation)) },
  { title: "Reference drawing, faster", note: "60 frames a second, each pixel averaged", ...drawRevolution(60, (rotation) => drawReferenceRecord(cover, rotation)) },
];

const page = `<!doctype html>
<meta charset="utf-8">
<title>celestial-melody record viewer</title>
<style>
  body { background: #111; color: #ddd; font: 15px/1.5 system-ui, sans-serif; margin: 24px; }
  main { display: flex; flex-wrap: wrap; gap: 32px; }
  figure { margin: 0; }
  figcaption { margin-top: 10px; }
  small { color: #999; display: block; }
  .panel { position: relative; width: 384px; height: 384px; background: #000; }
  canvas { width: 384px; height: 384px; image-rendering: pixelated; display: block; }
  /* Each panel pixel as a round LED with dark between, which is how the real panel breaks a picture up */
  .panel::after { content: ""; position: absolute; inset: 0;
    background: radial-gradient(circle, transparent 0 2.1px, #000 2.7px) 0 0 / 6px 6px; }
  p { max-width: 70ch; }
</style>
<h1>The record, ${RECORD_REVOLUTIONS_PER_MINUTE} turns a minute</h1>
<p>All three spin the same test cover at the same speed. Watch the white lettering and the edge of the sun.
In the first, single pixels wink out and hop; in the others they slide. Stand back or squint to see it the
way the panel is seen across a room.</p>
<main>
${records.map((record, index) => `  <figure>
    <div class="panel"><canvas id="record${index}" width="${WIDTH}" height="${HEIGHT}"></canvas></div>
    <figcaption>${record.title}<small>${record.note}</small></figcaption>
  </figure>`).join("\n")}
</main>
<script>
  const records = ${JSON.stringify(records.map(({ framesPerSecond, frameCount }) => ({ framesPerSecond, frameCount })))};
  const sheets = ${JSON.stringify(records.map(({ png }) => png))};

  records.forEach((record, index) => {
    record.context = document.getElementById("record" + index).getContext("2d");
    record.sheet = new Image();
    record.sheet.src = "data:image/png;base64," + sheets[index];
  });

  const draw = (now) => {
    for (const record of records) {
      const frameNumber = Math.floor((now / 1000) * record.framesPerSecond) % record.frameCount;
      const left = (frameNumber % ${SHEET_COLUMNS}) * ${WIDTH};
      const top = Math.floor(frameNumber / ${SHEET_COLUMNS}) * ${HEIGHT};
      record.context.drawImage(record.sheet, left, top, ${WIDTH}, ${HEIGHT}, 0, 0, ${WIDTH}, ${HEIGHT});
    }
    requestAnimationFrame(draw);
  };
  requestAnimationFrame(draw);
</script>
`;

writeFileSync("diagnostics/results/record-viewer.html", page);
console.log(`wrote diagnostics/results/record-viewer.html (${(page.length / 1e6).toFixed(1)} MB)`);
