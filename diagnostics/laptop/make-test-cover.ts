// Draws a 640x640 stand-in album cover (the size Spotify serves) and writes it as a JPEG, so every test
// spins the same picture. It has what real covers have: flat blocks, a smooth gradient, thin strokes like
// lettering, and small bright details on a dark ground.
//   npx tsx diagnostics/laptop/make-test-cover.ts
import { execFileSync } from "node:child_process";
import { writeFileSync } from "node:fs";

const SIZE = 640;
const BYTES_PER_PIXEL = 3;
const cover = new Uint8Array(SIZE * SIZE * BYTES_PER_PIXEL);

const setPixel = (x: number, y: number, [red, green, blue]: number[]) => {
  const offset = (y * SIZE + x) * BYTES_PER_PIXEL;
  cover[offset] = red;
  cover[offset + 1] = green;
  cover[offset + 2] = blue;
};

for (let y = 0; y < SIZE; y++) {
  for (let x = 0; x < SIZE; x++) {
    // A dusk sky: a smooth gradient, as a photograph has
    const down = y / SIZE;
    let color = [30 + 200 * down, 40 + 60 * down, 120 - 60 * down];

    // A sun: one large flat disc
    if (Math.hypot(x - 430, y - 250) < 110) color = [255, 190, 60];

    // Hills: a flat dark block with a hard, sloping edge
    if (y > 470 + 50 * Math.sin(x / 70) - x * 0.1) color = [18, 40, 34];

    // Lettering: bright strokes 10 pixels wide, which are one panel pixel wide once scaled to 64
    const isInTitle = y > 60 && y < 150 && x > 50 && x < 330;
    if (isInTitle && (Math.floor((x - 50) / 10) % 4 === 0 || (y > 100 && y < 110))) color = [255, 255, 255];

    // Stars: small bright details on the dark hills
    const isStar = (x % 80 === 40 || x % 80 === 41) && y % 60 > 28 && y % 60 < 40 && y > 520;
    if (isStar) color = [255, 255, 220];

    setPixel(x, y, color);
  }
}

const RAW_PATH = "diagnostics/assets/test-cover.rgb";
writeFileSync(RAW_PATH, cover);
execFileSync("ffmpeg", [
  "-y", "-loglevel", "error",
  "-f", "rawvideo", "-pixel_format", "rgb24", "-video_size", `${SIZE}x${SIZE}`, "-i", RAW_PATH,
  "-q:v", "3", "diagnostics/assets/test-cover.jpg",
]);
execFileSync("rm", [RAW_PATH]);
console.log("wrote diagnostics/assets/test-cover.jpg");
