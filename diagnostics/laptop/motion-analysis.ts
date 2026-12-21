// Measures how the product's record moves, with no panel, no timers and no Pi in the way: the frames are
// drawn one after another for exact angles. Anything this finds is in the drawing itself, so the mimic and
// the panel both show it.
//   npx tsx diagnostics/laptop/motion-analysis.ts
import { readFileSync } from "node:fs";

import { WIDTH, HEIGHT, createFrame, drawAlbumArt, drawRecord, setPixel } from "../../packages/display/src/index";
import type { Frame } from "../../packages/display/src/index";
import { decodeCover, drawReferenceRecord } from "./reference-record";
import type { Cover } from "./reference-record";

const FRAMES_PER_SECOND = 30;
const RECORD_REVOLUTIONS_PER_MINUTE = 10;
const FRAMES_PER_REVOLUTION = (FRAMES_PER_SECOND * 60) / RECORD_REVOLUTIONS_PER_MINUTE;
const RADIANS_PER_FRAME = (2 * Math.PI) / FRAMES_PER_REVOLUTION;
const BYTES_PER_PIXEL = 3;

const light = (frame: Frame, pixel: number) =>
  frame[pixel * BYTES_PER_PIXEL] + frame[pixel * BYTES_PER_PIXEL + 1] + frame[pixel * BYTES_PER_PIXEL + 2];

const statistics = (values: number[]) => {
  const mean = values.reduce((sum, value) => sum + value, 0) / values.length;
  const variance = values.reduce((sum, value) => sum + (value - mean) ** 2, 0) / values.length;
  return { mean, min: Math.min(...values), max: Math.max(...values), deviation: Math.sqrt(variance) };
};

const format = (value: number) => value.toFixed(2).padStart(7);

/**
 * Spins one small bright dot, with the record's outline taken away, and follows where its light is
 */
const followDot = (
  name: string,
  radius: number,
  startAngle: number,
  drawFrame: (frameNumber: number) => Frame,
) => {
  const outline = drawFrame(-1);
  const lights: number[] = [];
  const positionErrors: number[] = [];
  const steps: number[] = [];
  let framesWithNoDot = 0;
  let lastX = NaN;
  let lastY = NaN;

  for (let frameNumber = 0; frameNumber < FRAMES_PER_REVOLUTION; frameNumber++) {
    const frame = drawFrame(frameNumber);
    let total = 0;
    let sumX = 0;
    let sumY = 0;

    for (let pixel = 0; pixel < WIDTH * HEIGHT; pixel++) {
      const dotLight = light(frame, pixel) - light(outline, pixel);
      if (dotLight <= 0) continue;
      total += dotLight;
      sumX += dotLight * ((pixel % WIDTH) + 0.5);
      sumY += dotLight * (Math.floor(pixel / WIDTH) + 0.5);
    }

    // One fully lit panel pixel is 1
    lights.push(total / (255 * BYTES_PER_PIXEL));
    if (total === 0) {
      framesWithNoDot++;
      continue;
    }

    const angle = startAngle + frameNumber * RADIANS_PER_FRAME;
    const idealX = WIDTH / 2 + radius * Math.cos(angle);
    const idealY = HEIGHT / 2 + radius * Math.sin(angle);
    positionErrors.push(Math.hypot(sumX / total - idealX, sumY / total - idealY));

    if (!Number.isNaN(lastX)) steps.push(Math.hypot(sumX / total - lastX, sumY / total - lastY));
    lastX = sumX / total;
    lastY = sumY / total;
  }

  const lightStatistics = statistics(lights);
  const stepStatistics = statistics(steps);
  const idealStep = radius * RADIANS_PER_FRAME;

  console.log(
    `${name.padEnd(10)} radius ${radius.toFixed(1).padStart(4)} |`,
    `light ${format(lightStatistics.min)} to ${format(lightStatistics.max)} px, gone in`,
    `${String(framesWithNoDot).padStart(3)} frames |`,
    `off course by ${format(statistics(positionErrors).mean)} px mean ${format(statistics(positionErrors).max)} max |`,
    `step ${format(stepStatistics.min)} to ${format(stepStatistics.max)} px, even would be ${format(idealStep)}`,
  );
};

console.log(`One revolution at ${RECORD_REVOLUTIONS_PER_MINUTE} rpm and ${FRAMES_PER_SECOND} fps is`);
console.log(`${FRAMES_PER_REVOLUTION} frames, ${((RADIANS_PER_FRAME * 180) / Math.PI).toFixed(1)} degrees apart.\n`);
console.log("=== A dot one panel pixel across, on black, followed round one revolution");

const COVER_SCALE = 10;
for (const radius of [6, 12, 20, 28]) {
  // The product spins a 64x64 picture, so its dot is one pixel of that
  const productDot = createFrame();
  setPixel(productDot, WIDTH / 2 + radius, HEIGHT / 2, 0xffffff);
  // The dot sits on the pixel whose middle is half a pixel out and down from the centre line
  const productRadius = Math.hypot(radius + 0.5, 0.5);
  const startAngle = Math.atan2(0.5, radius + 0.5);
  followDot("product", productRadius, startAngle, (frameNumber) =>
    drawRecord(frameNumber < 0 ? createFrame() : productDot, frameNumber * RADIANS_PER_FRAME),
  );

  // The reference spins the full size cover, where the same dot is a block of 10x10
  const size = WIDTH * COVER_SCALE;
  const blank: Cover = { width: size, height: size, data: new Uint8Array(size * size * 4) };
  const dot: Cover = { width: size, height: size, data: new Uint8Array(size * size * 4) };
  for (let y = 0; y < COVER_SCALE; y++) {
    for (let x = 0; x < COVER_SCALE; x++) {
      const offset = ((size / 2 + y) * size + (size / 2 + radius * COVER_SCALE + x)) * 4;
      dot.data.fill(255, offset, offset + 3);
    }
  }
  followDot("reference", productRadius, startAngle, (frameNumber) =>
    drawReferenceRecord(frameNumber < 0 ? blank : dot, frameNumber * RADIANS_PER_FRAME),
  );
}

console.log("\n=== The test cover, one revolution");
const jpegBytes = readFileSync("diagnostics/assets/test-cover.jpg");
const albumArt = drawAlbumArt(jpegBytes);
const cover = decodeCover(jpegBytes);

const isLettering = (frame: Frame, pixel: number) => light(frame, pixel) > 3 * 200;

const describe = (name: string, drawFrame: (frameNumber: number) => Frame) => {
  const totalLights: number[] = [];
  const letteringPixels: number[] = [];
  const letteringLight: number[] = [];

  for (let frameNumber = 0; frameNumber < FRAMES_PER_REVOLUTION; frameNumber++) {
    const frame = drawFrame(frameNumber);
    let total = 0;
    let lettering = 0;
    let brightLight = 0;

    for (let pixel = 0; pixel < WIDTH * HEIGHT; pixel++) {
      total += light(frame, pixel);
      if (isLettering(frame, pixel)) lettering++;
      // Light above the brightest thing on the cover that isn't white (the sun), so only lettering counts
      brightLight += Math.max(0, frame[pixel * BYTES_PER_PIXEL + 2] - 130);
    }

    totalLights.push(total);
    letteringPixels.push(lettering);
    letteringLight.push(brightLight);
  }

  const frameToFrame = (values: number[]) =>
    statistics(values.slice(1).map((value, index) => Math.abs(value - values[index]) / statistics(values).mean)).mean * 100;

  console.log(
    `${name.padEnd(10)} | whole picture's light changes ${format(frameToFrame(totalLights))}% a frame |`,
    `white lettering pixels ${statistics(letteringPixels).min} to ${statistics(letteringPixels).max} |`,
    `lettering's light changes ${format(frameToFrame(letteringLight))}% a frame`,
  );
};

describe("product", (frameNumber) => drawRecord(albumArt, frameNumber * RADIANS_PER_FRAME));
describe("reference", (frameNumber) => drawReferenceRecord(cover, frameNumber * RADIANS_PER_FRAME));
