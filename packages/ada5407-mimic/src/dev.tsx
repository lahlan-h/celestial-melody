import Matrix from "./index";
import { WIDTH, HEIGHT } from "@celestial-melody/display";

const FRAMES_PER_SECOND = 30;
const RIPPLE_WIDTH = 4;
const RIPPLE_SPEED = 3;

const buildFrame = (elapsedMs: number) => {
  const seconds = elapsedMs / 1000;

  return Array.from({ length: WIDTH * HEIGHT }, (_, i) => {
    const x = i % WIDTH;
    const y = Math.floor(i / WIDTH);

    const distance = Math.hypot(x - WIDTH / 2, y - HEIGHT / 2);
    const wave = Math.sin(distance / RIPPLE_WIDTH - seconds * RIPPLE_SPEED);
    const level = Math.round(((wave + 1) / 2) * 255);

    return (level << 8) | (255 - level);
  });
};

console.clear();

const matrix = new Matrix();
matrix.setBrightness(80);

const startedAt = Date.now();

setInterval(() => {
  matrix.show(buildFrame(Date.now() - startedAt));
}, 1000 / FRAMES_PER_SECOND);
