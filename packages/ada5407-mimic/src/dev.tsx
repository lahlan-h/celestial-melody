import Matrix from "./index";
import { WIDTH, HEIGHT, createFrame, setPixel } from "@celestial-melody/display";

const FRAMES_PER_SECOND = 30;
const RIPPLE_WIDTH = 4;
const RIPPLE_SPEED = 3;

const buildFrame = (elapsedMs: number) => {
  const seconds = elapsedMs / 1000;
  const frame = createFrame();

  for (let y = 0; y < HEIGHT; y++) {
    for (let x = 0; x < WIDTH; x++) {
      const distance = Math.hypot(x - WIDTH / 2, y - HEIGHT / 2);
      const wave = Math.sin(distance / RIPPLE_WIDTH - seconds * RIPPLE_SPEED);
      const level = Math.round(((wave + 1) / 2) * 255);

      setPixel(frame, x, y, (level << 8) | (255 - level));
    }
  }

  return frame;
};

console.clear();

const matrix = new Matrix();

const startedAt = Date.now();

setInterval(() => {
  matrix.show(buildFrame(Date.now() - startedAt));
}, 1000 / FRAMES_PER_SECOND);
