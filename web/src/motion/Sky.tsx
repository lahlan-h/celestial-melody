import { useEffect, useRef } from "react";

import { fillDot, fillStar, fitCanvas, makeRandom } from "../theme/drawing";
import { useTheme } from "../theme/useTheme";
import styles from "./Sky.module.css";

// The stars stand a little wider than the screen, for the Dial to turn them
const SPARE_WIDTH = 80;
const LEAST_HEIGHT = 900;
const AREA_PER_STAR = 5_200;
const SHIFT_PER_PAGE = 14;
const SEED = 77;

let stars: HTMLCanvasElement | null = null;

/** Turns the sky with the Dial. The place counts the pages from the left, with what lies between two of them. */
export const turnSky = (place: number) => {
  if (stars) stars.style.transform = `translateX(${(-place * SHIFT_PER_PAGE).toFixed(2)}px)`;
};

const drawStars = (canvas: HTMLCanvasElement, isDarkMode: boolean) => {
  const width = window.innerWidth + SPARE_WIDTH;
  const height = Math.max(window.innerHeight, LEAST_HEIGHT);
  canvas.style.width = `${width}px`;
  canvas.style.height = `${height}px`;
  const pen = fitCanvas(canvas, width, height);
  const random = makeRandom(SEED);

  for (let star = 0; star < (width * height) / AREA_PER_STAR; star++) {
    const x = random() * width;
    const y = random() * height;
    const isLarge = random() > 0.955;
    // In the morning only the top of the sky still has its stars
    const strength = isDarkMode ? 1 : Math.max(0, 1 - y / (height * 0.55));
    pen.fillStyle = isDarkMode ? (isLarge ? "#ADD8E6" : "#DBE9F2") : "#FFFFFF";
    pen.globalAlpha = (isLarge ? 0.7 : 0.12 + random() * 0.34) * strength;
    if (isLarge) fillStar(pen, x, y, 3.5 + random() * 3);
    else fillDot(pen, x, y, 0.5 + random() * 0.7);
  }
};

/** The sky behind every page and every gate: a starry night, or a morning with the last stars. */
const Sky = () => {
  const { isDarkMode } = useTheme();
  const canvas = useRef<HTMLCanvasElement>(null);

  useEffect(() => {
    stars = canvas.current;
    return () => {
      stars = null;
    };
  }, []);

  useEffect(() => {
    let drawnWidth = window.innerWidth;
    drawStars(canvas.current!, isDarkMode);
    // A phone's browser changes the height with every scroll, as its bar comes and goes
    const follow = () => {
      if (window.innerWidth === drawnWidth) return;
      drawnWidth = window.innerWidth;
      drawStars(canvas.current!, isDarkMode);
    };
    window.addEventListener("resize", follow);
    return () => window.removeEventListener("resize", follow);
  }, [isDarkMode]);

  return (
    <div className={styles.sky} aria-hidden="true">
      <canvas ref={canvas} className={styles.stars} />
    </div>
  );
};

export default Sky;
