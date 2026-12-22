// The Fly-by: when the dashboard is opened on Home, the logo's planet passes over the panel and wakes its lamps, and
// the header catches it. What it passes leans towards it and springs back.
import { PANEL_SIZE } from "../display/previewStream";
import { DARK, LAMP_COUNT, packLamp, readBlue, readGreen, readRed, type LampEffect } from "./lamps";
import { clamp } from "../clamp";
import { prefersReducedMotion } from "./reducedMotion";

const FLIGHT_SECONDS = 0.82;
const TOTAL_SECONDS = 1.25;
const STEP_SECONDS = 1 / 60;
/** Springs are worked out in smaller steps than are shown, or a stiff one would fly apart. */
const PARTS_PER_STEP = 4;
const LOGO_SIZE = 28;
/** How fast a lamp hears of the planet, in pixels a second. */
const WAVE_SPEED = 900;
const GLINT_AFTER_MS = 1_500;

interface Point {
  x: number;
  y: number;
}

interface PathPoint extends Point {
  seconds: number;
  size: number;
}

let isDue = true;
let endFlight = () => {};

/** Whoever is already using the pages does not wait for the planet, and does not get it later either. */
export const cancelFlyBy = () => {
  isDue = false;
  endFlight();
};

/** A parabola, the path of a body that passes once and never returns, and then the header's spring. */
const planPath = (panel: DOMRect, home: Point): { path: PathPoint[]; caughtAt: number } => {
  const start = { x: window.innerWidth + 46, y: panel.bottom + panel.height * 0.1 };
  // Bent round a mass that is low in the panel
  const bend = { x: panel.x + panel.width * 0.28, y: panel.y + panel.height * 0.98 };
  const along = (share: number, axis: "x" | "y") =>
    (1 - share) ** 2 * start[axis] + 2 * share * (1 - share) * bend[axis] + share * share * home[axis];

  const path: PathPoint[] = [];
  let caughtAt = 0;
  const off = { x: 0, y: 0 };
  const speed = { x: 0, y: 0 };
  for (let seconds = 0; seconds <= TOTAL_SECONDS; seconds += STEP_SECONDS) {
    const share = seconds / FLIGHT_SECONDS;
    if (share < 1) {
      const point = { x: along(share, "x"), y: along(share, "y") };
      const last = path.at(-1);
      if (last) {
        speed.x = (point.x - last.x) / STEP_SECONDS;
        speed.y = (point.y - last.y) / STEP_SECONDS;
      }
      path.push({ seconds, ...point, size: LOGO_SIZE + 74 * Math.min(1, (1 - share) / 0.42) ** 1.3 });
      continue;
    }
    if (caughtAt === 0) {
      caughtAt = path.length;
      speed.x *= 0.5;
      speed.y *= 0.5;
    }
    for (const axis of ["x", "y"] as const) {
      for (let part = 0; part < PARTS_PER_STEP; part++) {
        const time = STEP_SECONDS / PARTS_PER_STEP;
        speed[axis] += (-900 * off[axis] - 26 * speed[axis]) * time;
        off[axis] += speed[axis] * time;
      }
    }
    path.push({ seconds, x: home.x + off.x, y: home.y + off.y, size: LOGO_SIZE });
  }
  return { path, caughtAt };
};

const lean = (element: Element, path: readonly PathPoint[]) => {
  const { left, right, x, y, width, height } = element.getBoundingClientRect();
  const centre = { x: x + width / 2, y: y + height / 2 };
  const off = { x: 0, y: 0 };
  const speed = { x: 0, y: 0 };
  const moments = path.map((planet) => {
    // A wide element is pulled at the part of it that is nearest
    const away = { x: planet.x - (clamp(planet.x, left, right) + centre.x) / 2, y: planet.y - centre.y };
    const distance = away.x ** 2 + away.y ** 2 + 110 ** 2;
    const pull = planet.seconds < FLIGHT_SECONDS ? (2e6 * planet.size) / (distance * Math.sqrt(distance)) : 0;
    for (const axis of ["x", "y"] as const) {
      for (let part = 0; part < PARTS_PER_STEP; part++) {
        const time = STEP_SECONDS / PARTS_PER_STEP;
        speed[axis] += (away[axis] * pull - 420 * off[axis] - 17 * speed[axis]) * time;
        off[axis] += speed[axis] * time;
      }
    }
    return { transform: `translate(${off.x.toFixed(2)}px,${off.y.toFixed(2)}px)` };
  });
  return element.animate([...moments, { transform: "none" }], TOTAL_SECONDS * 1_000);
};

/** When each lamp is woken: once the planet has been nearest to it. */
const planWaking = (path: readonly PathPoint[], caughtAt: number, panel: DOMRect): Float32Array => {
  const pitch = panel.width / PANEL_SIZE;
  const wokenAt = new Float32Array(LAMP_COUNT);
  for (let index = 0; index < LAMP_COUNT; index++) {
    const x = panel.x + ((index % PANEL_SIZE) + 0.5) * pitch;
    const y = panel.y + (Math.floor(index / PANEL_SIZE) + 0.5) * pitch;
    let nearest = Infinity;
    for (let step = 1; step < caughtAt; step++) {
      const planet = path[step]!;
      const distance = Math.hypot(planet.x - x, planet.y - y);
      if (distance >= nearest) continue;
      nearest = distance;
      wokenAt[index] = planet.seconds + distance / WAVE_SPEED;
    }
  }
  return wokenAt;
};

/** Draws the logo's planet in lamps, where the panel is behind it. */
const drawPlanet = (pen: CanvasRenderingContext2D, x: number, y: number, size: number) => {
  const radius = size * 0.27;
  const drawRing = (from: number, to: number) => {
    pen.beginPath();
    pen.ellipse(0, 0, size * 0.56, size * 0.13, 0, from, to);
    pen.lineWidth = Math.max(1, size * 0.07);
    pen.strokeStyle = "#FFFFFF";
    pen.stroke();
  };
  pen.save();
  pen.translate(x, y);
  pen.rotate(-0.616);
  drawRing(Math.PI, 2 * Math.PI);
  const light = pen.createRadialGradient(radius * 0.2, radius * 0.5, 0, radius * 0.1, radius * 0.3, radius * 1.5);
  light.addColorStop(0, "#FFFFFF");
  light.addColorStop(0.35, "#ADD8E6");
  light.addColorStop(1, "#174A63");
  pen.fillStyle = light;
  pen.beginPath();
  pen.arc(0, 0, radius, 0, Math.PI * 2);
  pen.fill();
  drawRing(0, Math.PI);
  pen.restore();
};

/** The words that open something swell once and settle, so that they are noticed. */
const glint = (page: Element) => {
  page.querySelectorAll("[data-word]").forEach((word, index) => {
    for (const line of word.querySelectorAll("u")) {
      line.animate(
        [
          { textDecorationThickness: "2px" },
          { textDecorationThickness: "7px", opacity: 0.75 },
          { textDecorationThickness: "2px" },
        ],
        { duration: 620, delay: index * 180, easing: "ease-in-out" },
      );
    }
  });
};

/**
 * Begins the flight over a panel, once for each time the dashboard is loaded. Returns what it does to the lamps, or
 * null when there is no flight.
 */
export const beginFlyBy = (panel: Element): LampEffect | null => {
  const logo = document.querySelector<HTMLElement>("[data-logo]");
  const page = panel.closest("section");
  if (!isDue || !logo || !page) return null;
  isDue = false;
  if (prefersReducedMotion()) return null;

  const box = panel.getBoundingClientRect();
  const spot = logo.getBoundingClientRect();
  const { path, caughtAt } = planPath(box, { x: spot.x + spot.width / 2, y: spot.y + spot.height / 2 });
  const wokenAt = planWaking(path, caughtAt, box);
  const pitch = box.width / PANEL_SIZE;

  const planet = logo.querySelector("img")!.cloneNode() as HTMLImageElement;
  Object.assign(planet.style, {
    position: "fixed",
    zIndex: "9",
    top: "0",
    left: "0",
    margin: `${-LOGO_SIZE / 2}px`,
    pointerEvents: "none",
  });
  document.body.append(planet);
  logo.style.visibility = "hidden";
  const flight = planet.animate(
    path.map(({ x, y, size }) => ({ transform: `translate(${x}px,${y}px) scale(${size / LOGO_SIZE})` })),
    { duration: TOTAL_SECONDS * 1_000, fill: "both" },
  );
  const leaning = [...page.querySelectorAll("[data-line]")]
    .filter((line) => !line.contains(panel))
    .map((line) => lean(line, path));
  const glinting = setTimeout(() => glint(page), GLINT_AFTER_MS);
  const began = performance.now();
  let isOver = false;

  endFlight = () => {
    if (isOver) return;
    isOver = true;
    flight.cancel();
    leaning.forEach((animation) => animation.cancel());
    clearTimeout(glinting);
    planet.remove();
    logo.style.visibility = "";
  };
  flight.onfinish = () => {
    planet.remove();
    logo.style.visibility = "";
  };

  const locate = (now: number) => {
    const seconds = Math.max(0, (now - began) / 1_000);
    return { seconds, planetNow: path[Math.min(path.length - 1, Math.round(seconds / STEP_SECONDS))]! };
  };

  /** Over the panel the planet is drawn in lamps, so the picture of it is cut out there. */
  const cutOut = ({ x, y, size }: PathPoint) => {
    const scale = size / LOGO_SIZE;
    const within = (at: number, centre: number) =>
      clamp((at - centre) / scale + LOGO_SIZE / 2, 0, LOGO_SIZE).toFixed(2);
    const [left, right] = [within(box.left, x), within(box.right, x)];
    const [top, bottom] = [within(box.top, y), within(box.bottom, y)];
    planet.style.clipPath =
      `path(evenodd,"M0 0H${LOGO_SIZE}V${LOGO_SIZE}H0ZM${left} ${top}H${right}V${bottom}H${left}Z")`;
  };

  let latest = began;
  return {
    draw: (live, lamps, now) => {
      latest = now;
      const { seconds } = locate(now);
      if (isOver || seconds > TOTAL_SECONDS + 0.2) {
        lamps.set(live);
        return "over";
      }
      for (let index = 0; index < LAMP_COUNT; index++) {
        const awakeFor = seconds - wokenAt[index]!;
        const lamp = awakeFor > 0 ? live[index]! : DARK;
        // Woken, it flashes for a moment
        const flash = awakeFor > 0 ? Math.max(0, 1 - awakeFor / 0.13) ** 2 : 0;
        lamps[index] = packLamp(
          Math.min(255, readRed(lamp) + 120 * flash),
          Math.min(255, readGreen(lamp) + 170 * flash),
          Math.min(255, readBlue(lamp) + 200 * flash),
        );
      }
      return "moving";
    },
    decorate: (pen) => {
      const { seconds, planetNow } = locate(latest);
      if (seconds >= FLIGHT_SECONDS) {
        planet.style.clipPath = "";
        return;
      }
      drawPlanet(pen, (planetNow.x - box.x) / pitch, (planetNow.y - box.y) / pitch, planetNow.size / pitch);
      cutOut(planetNow);
    },
  };
};
