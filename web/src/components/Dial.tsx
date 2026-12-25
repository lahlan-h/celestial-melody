import { useCallback, useEffect, useLayoutEffect, useRef } from "react";
import type { MouseEvent } from "react";

import { prefersReducedMotion } from "../motion/reducedMotion";
import { turnSky } from "../motion/Sky";
import { turnDial } from "../motion/tuning";
import { navigate, PAGE_NAMES, PAGES, toHref, useRoute, type PageName } from "../router/router";
import { useTheme } from "../theme/useTheme";
import Star from "./Star";
import { traceStar } from "./tracing";
import styles from "./Dial.module.css";

const HEIGHT = 28;
const MARKS = 52;

/** Draws the scale with its hand at a place counted in pages. Marks near the hand stand out, and stir as it moves. */
const drawScale = (canvas: HTMLCanvasElement, place: number, stir: number) => {
  const width = canvas.clientWidth;
  if (width === 0) return;
  const theme = getComputedStyle(canvas);
  const link = theme.getPropertyValue("--link");
  const muted = theme.getPropertyValue("--text-muted");
  const text = theme.getPropertyValue("--text");
  const pixelRatio = Math.min(window.devicePixelRatio || 1, 3);
  if (canvas.width !== Math.round(width * pixelRatio)) {
    canvas.width = Math.round(width * pixelRatio);
    canvas.height = HEIGHT * pixelRatio;
  }
  const pen = canvas.getContext("2d")!;
  const count = PAGES.length;
  const toX = (page: number) => ((page + 0.5) / count) * width;
  const nearness = (pagesAway: number) => Math.exp(-pagesAway * pagesAway * 14);

  pen.setTransform(pixelRatio, 0, 0, pixelRatio, 0, 0);
  pen.clearRect(0, 0, width, HEIGHT);
  pen.lineCap = "round";
  pen.lineWidth = 1.5;
  for (let mark = 0; mark <= MARKS; mark++) {
    const page = (mark / MARKS) * count - 0.5;
    // A page's star stands here
    if (Math.abs(page - Math.round(page)) < 0.1) continue;
    const near = nearness(page - place);
    pen.globalAlpha = 0.3 + 0.5 * near;
    pen.strokeStyle = near > 0.3 ? link : muted;
    pen.beginPath();
    pen.moveTo(toX(page), 9);
    pen.lineTo(toX(page), 12 + near * (5 + stir * 6));
    pen.stroke();
  }
  for (let page = 0; page < count; page++) {
    const near = nearness(page - place);
    pen.save();
    pen.translate(toX(page), 11);
    pen.globalAlpha = 0.55 + 0.45 * near;
    pen.fillStyle = near > 0.3 ? link : muted;
    pen.fill(new Path2D(traceStar(4 + 3.5 * near)));
    pen.restore();
  }
  pen.globalAlpha = 1;
  pen.strokeStyle = text;
  pen.lineWidth = 2.5;
  pen.beginPath();
  pen.moveTo(toX(place), 21);
  pen.lineTo(toX(place), 26);
  pen.stroke();
};

/** The way between the four pages, at the foot of the screen: a radio's dial with a star for each of them. */
const Dial = ({ hasUpdate }: { hasUpdate: boolean }) => {
  const { page, detail } = useRoute();
  const { isDarkMode } = useTheme();
  const canvas = useRef<HTMLCanvasElement>(null);
  const station = PAGES.indexOf(page);
  /** Where the hand is, which is between two pages while it moves. */
  const place = useRef(station);

  const moveTo = useCallback((next: number, stir = 0) => {
    place.current = next;
    drawScale(canvas.current!, next, stir);
    turnSky(next);
  }, []);

  useLayoutEffect(() => {
    if (place.current === station) return;
    if (prefersReducedMotion()) {
      moveTo(station);
      return;
    }
    return turnDial(place.current, station, moveTo);
  }, [station, moveTo]);

  // After the page has taken on the colours of the theme, which are read from it
  useEffect(() => moveTo(place.current), [isDarkMode, moveTo]);

  // Stops as the scale leaves the page: a size of nothing is still reported a moment later
  useLayoutEffect(() => {
    const resizing = new ResizeObserver(() => moveTo(place.current));
    resizing.observe(canvas.current!);
    return () => resizing.disconnect();
  }, [moveTo]);

  const goTo = (event: MouseEvent, chosen: PageName) => {
    // A new tab or window is the browser's business
    if (event.metaKey || event.ctrlKey || event.shiftKey) return;
    event.preventDefault();
    if (chosen === page && detail === null) {
      window.scrollTo({ top: 0, behavior: prefersReducedMotion() ? "auto" : "smooth" });
    } else {
      navigate(chosen);
    }
  };

  return (
    <nav className={styles.navigation} aria-label="Pages">
      <div className={styles.dial}>
        <canvas ref={canvas} className={styles.scale} aria-hidden="true" />
        <div className={styles.stations}>
          {PAGES.map((each) => (
            <a
              key={each}
              className={styles.station}
              href={toHref(each)}
              aria-current={each === page ? "page" : undefined}
              onClick={(event) => goTo(event, each)}
            >
              {PAGE_NAMES[each]}
              {each === "settings" && hasUpdate && <Star className={styles.news} label="Update ready" />}
            </a>
          ))}
        </div>
      </div>
    </nav>
  );
};

export default Dial;
