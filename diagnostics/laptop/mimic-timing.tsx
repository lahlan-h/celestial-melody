// Runs the real mimic and the real render loop on the record scene, and times two things: how evenly the
// render loop hands frames over, and how evenly Ink writes them to the terminal. The Spotify side is left
// out: the scene spins the test cover for RUN_SECONDS. Give it a terminal to draw in:
//   TSX_TSCONFIG_PATH=packages/ada5407-mimic/tsconfig.json NODE_ENV=production \
//     script -q /dev/null npx tsx diagnostics/laptop/mimic-timing.tsx
import { readFileSync, writeFileSync } from "node:fs";

import Matrix from "../../packages/ada5407-mimic/src/index";
import { Screen } from "../../packages/core/src/screen";
import { drawAlbumArt, drawRecord } from "../../packages/display/src/index";
import type { Display, Scene } from "../../packages/display/src/index";

const RUN_SECONDS = 20;
const RECORD_REVOLUTIONS_PER_MINUTE = 10;
const RECORD_RADIANS_PER_MS = (RECORD_REVOLUTIONS_PER_MINUTE * 2 * Math.PI) / 60_000;

const framesShownAt: number[] = [];
const terminalWrites: { at: number; bytes: number }[] = [];

const writeToTerminal = process.stdout.write.bind(process.stdout);
process.stdout.write = ((chunk: string | Uint8Array, ...rest: never[]) => {
  terminalWrites.push({ at: performance.now(), bytes: chunk.length });
  return writeToTerminal(chunk, ...rest);
}) as typeof process.stdout.write;

const mimic = new Matrix();
const timedMimic: Display = {
  show(frame) {
    framesShownAt.push(performance.now());
    mimic.show(frame);
  },
};

// The record scene as packages/core/src/screen-thread-worker.ts makes it, always spinning
const albumArt = drawAlbumArt(readFileSync("diagnostics/assets/test-cover.jpg"));
let rotationRadians = 0;
let lastDrawnAtElapsedMs = 0;
const recordScene: Scene = {
  drawFrame(elapsedMs) {
    rotationRadians += RECORD_RADIANS_PER_MS * (elapsedMs - lastDrawnAtElapsedMs);
    lastDrawnAtElapsedMs = elapsedMs;
    return drawRecord(albumArt, rotationRadians);
  },
};

new Screen(timedMimic).show(recordScene);

const describeGaps = (times: number[]) => {
  const gaps = times.slice(1).map((time, index) => time - times[index]).sort((a, b) => a - b);
  const at = (fraction: number) => gaps[Math.min(gaps.length - 1, Math.floor(fraction * gaps.length))].toFixed(1);
  const mean = gaps.reduce((sum, gap) => sum + gap, 0) / gaps.length;
  return `${times.length} in all, gaps in ms: least ${at(0)}, median ${at(0.5)}, 95% under ${at(0.95)}, 99% under ${at(0.99)}, most ${at(1)}, mean ${mean.toFixed(1)}`;
};

setTimeout(() => {
  // Ink writes a frame as several pieces. Pieces within 2 ms of each other are one write of a frame
  const frameWritesAt = terminalWrites.filter(({ at }, index) => index === 0 || at - terminalWrites[index - 1].at > 2).map(({ at }) => at);
  const bytes = terminalWrites.reduce((sum, write) => sum + write.bytes, 0);

  writeFileSync(
    "diagnostics/results/laptop-mimic-timing.txt",
    [
      `node ${process.version}, ${RUN_SECONDS} s of the record at 30 fps asked for`,
      `frames handed to the mimic by the render loop: ${describeGaps(framesShownAt)}`,
      `frames Ink wrote to the terminal:               ${describeGaps(frameWritesAt)}`,
      `Ink wrote ${(bytes / 1e6).toFixed(1)} MB, ${Math.round(bytes / frameWritesAt.length / 1000)} kB a frame written`,
      "",
    ].join("\n"),
  );
  process.exit(0);
}, RUN_SECONDS * 1000);
