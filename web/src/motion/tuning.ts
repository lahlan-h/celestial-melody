// The Dial's way of changing page, as a radio is tuned: the old page's lines are pulled off to one side, and the
// new page's swing in from the other and settle. A line is any element with a data-line attribute.
import { clamp } from "../clamp";

export const TUNING_MS = 350;
/** By then the old page is out of sight. */
export const LEAVING_MS = 110;

const MOST_LINES = 16;
const SWING_STEPS = 14;
const ANIMATION_ID = "tuning";

/** How much of the way to the next page is left at a moment from 0 to 1: past the end it swings back, twice. */
export const measureLeft = (moment: number, pagesAway = 1): number => {
  const left = Math.exp(-4 * moment) * Math.cos(2.2 * Math.PI * moment) * (1 - moment);
  // Coming from further away it does not swing further past the end
  return left < 0 ? left / pagesAway : left;
};

const SWINGS = Array.from({ length: SWING_STEPS + 1 }, (_, step) => measureLeft(step / SWING_STEPS));

/** Lines do not all move alike, or the page would move as one sheet of glass. */
const looseness = (line: number) => 0.6 + 0.4 * Math.sin(line * 1.9 + 0.8);

const findLines = (page: Element): Element[] => {
  const lines = [...page.querySelectorAll("[data-line]")].filter((line) => {
    const { top, bottom } = line.getBoundingClientRect();
    return bottom > 0 && top < window.innerHeight;
  });
  return lines.length > 0 ? lines.slice(0, MOST_LINES) : [page];
};

/** Tunes from one page to another. The way is 1 for a page further right on the dial, and -1 for one further left. */
export const tunePages = (from: Element, to: Element, way: number) => {
  for (const element of document.querySelectorAll("[data-line]")) {
    for (const animation of element.getAnimations()) if (animation.id === ANIMATION_ID) animation.cancel();
  }

  findLines(from).forEach((line, index) => {
    line.animate(
      [
        { transform: "none", opacity: 1 },
        { transform: `translateX(${-way * 80 * looseness(index)}px)`, opacity: 0 },
      ],
      { id: ANIMATION_ID, duration: LEAVING_MS, easing: "cubic-bezier(.5,0,.9,.6)", fill: "forwards" },
    );
  });

  findLines(to).forEach((line, index) => {
    const reach = way * 130 * looseness(index + 3);
    const delay = 60 + Math.min(index, 9) * 5;
    line.animate(
      SWINGS.map((left) => ({ transform: `translateX(${(left * reach).toFixed(2)}px)` })),
      { id: ANIMATION_ID, duration: TUNING_MS - delay, delay, fill: "backwards" },
    );
    line.animate([{ opacity: 0 }, { opacity: 1 }], { id: ANIMATION_ID, duration: 60, delay, fill: "backwards" });
  });
};

/** Going further in on the same page, as into an album: its lines come up into place. */
export const raiseLines = (page: Element) => {
  for (const line of findLines(page)) {
    line.animate(
      [
        { opacity: 0, transform: "translateY(8px)" },
        { opacity: 1, transform: "none" },
      ],
      { duration: 200, easing: "ease-out" },
    );
  }
};

/** For a phone that asks for less motion: the page that is opened fades in where it stands. */
export const fadeIn = (element: Element) => element.animate([{ opacity: 0.4 }, { opacity: 1 }], 200);

/** Follows the hand of the dial from one place to another, once a frame. Returns the way to stop it. */
export const turnDial = (
  from: number,
  to: number,
  /** Told where the hand is and how much it stirs the marks round it, from 0 to 1. */
  onMove: (place: number, stir: number) => void,
): (() => void) => {
  const began = performance.now();
  const step = (now: number) => {
    const moment = clamp((now - began) / TUNING_MS);
    onMove(to + (from - to) * measureLeft(moment, Math.abs(to - from) || 1), Math.sin(Math.PI * moment));
    if (moment < 1) frame = requestAnimationFrame(step);
  };
  let frame = requestAnimationFrame(step);
  return () => cancelAnimationFrame(frame);
};
