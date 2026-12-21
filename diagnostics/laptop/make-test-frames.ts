// Draws one revolution of the record ahead of time, for the Pi's testers to play back. The Pi then does no
// drawing during a test, so a test of the panel isn't also a test of how fast the Pi can draw. Two files,
// each FRAMES_PER_REVOLUTION frames of 64x64 RGB:
//   record-product-drawing.rgb     drawn by the product's own drawRecord
//   record-reference-drawing.rgb   drawn by reference-record.ts
// At 200 refreshes a second, a frame every refresh is 10 turns a minute.
//   npx tsx diagnostics/laptop/make-test-frames.ts
import { readFileSync, writeFileSync } from "node:fs";

import { drawAlbumArt, drawRecord } from "../../packages/display/src/index";
import type { Frame } from "../../packages/display/src/index";
import { decodeCover, drawReferenceRecord } from "./reference-record";

const FRAMES_PER_REVOLUTION = 1200;

const jpegBytes = readFileSync("diagnostics/assets/test-cover.jpg");
const albumArt = drawAlbumArt(jpegBytes);
const cover = decodeCover(jpegBytes);

const writeRevolution = (path: string, drawFrame: (rotationRadians: number) => Frame) => {
  const frames = Array.from({ length: FRAMES_PER_REVOLUTION }, (_, frameNumber) =>
    Buffer.from(drawFrame((frameNumber / FRAMES_PER_REVOLUTION) * 2 * Math.PI)),
  );
  writeFileSync(path, Buffer.concat(frames));
  console.log("wrote", path);
};

writeRevolution("diagnostics/pi/kit/record-product-drawing.rgb", (rotation) => drawRecord(albumArt, rotation));
writeRevolution("diagnostics/pi/kit/record-reference-drawing.rgb", (rotation) => drawReferenceRecord(cover, rotation));
