// The Tip: switched off, the panel is tipped to one side. Its lamps slide into a dune of embers there, the ball in
// the switch rolls to its other end, and switched on again both are thrown back.
import { PANEL_SIZE } from "../display/previewStream";
import { DARK, dimLamp, LAMP_COUNT, readBlue, readGreen, readLevel, readRed, type LampEffect } from "./lamps";
import { clamp } from "../clamp";

const FALL_MS = 620;
const RISE_MS = 560;
/** How brightly an ember glows once it lies still. */
const EMBER = 0.2;
// Dimmer than this a lamp is part of the background, which fades instead of falling
const LEAST_LEVEL = 35;
// The panel needs a moment to light up. Until it does, the picture that rose stays.
const LONGEST_WAIT_MS = 2_500;

export interface Tip extends LampEffect {
  turn: (isOn: boolean) => void;
  /** Whether the picture is on its way back up, and can fall again from where it is. */
  isRising: () => boolean;
  /** Lets everything lie as it fell, for a phone that asks for less motion. */
  lieStill: () => void;
}

/** Makes the fall of a picture, or returns null when nothing in it is lit. */
export const makeTip = (picture: Uint32Array): Tip | null => {
  const lit: number[] = [];
  const isLit = new Uint8Array(LAMP_COUNT);
  picture.forEach((lamp, index) => {
    if (readLevel(lamp) < LEAST_LEVEL) return;
    lit.push(index);
    isLit[index] = 1;
  });
  if (lit.length === 0) return null;

  // The warm embers end on top. The dune is higher the more there is to lie in it.
  const warmth = (index: number) => {
    const lamp = picture[index]!;
    return readRed(lamp) + readGreen(lamp) * 2 - readBlue(lamp);
  };
  lit.sort((a, b) => warmth(a) - warmth(b));
  const cells = layDune(clamp(Math.sqrt(lit.length / 900), 0.35, 1));

  const restingPlace = new Uint16Array(LAMP_COUNT);
  const fallsAfter = new Float32Array(LAMP_COUNT);
  const fallsFor = new Float32Array(LAMP_COUNT);
  const risesAfter = new Float32Array(LAMP_COUNT);
  for (let start = 0; start < cells.length; ) {
    const row = Math.floor(cells[start]! / PANEL_SIZE);
    let end = start;
    while (end < cells.length && Math.floor(cells[end]! / PANEL_SIZE) === row) end++;
    // Each row of the dune takes its share of the lamps, and they keep their order from left to right
    const share = (cell: number) => Math.floor((cell * lit.length) / cells.length);
    const layer = lit.slice(share(start), share(end)).sort((a, b) => (a % PANEL_SIZE) - (b % PANEL_SIZE));
    layer.forEach((index, order) => {
      const x = index % PANEL_SIZE;
      const y = Math.floor(index / PANEL_SIZE);
      restingPlace[index] = cells[start + Math.floor((order * (end - start)) / layer.length)]!;
      fallsAfter[index] = (PANEL_SIZE - 1 - y) * 2.2 + x * 1.3 + Math.random() * 55;
      fallsFor[index] = 130 + 27 * Math.sqrt(Math.max(1, row - y));
      risesAfter[index] = (row - 42) * 7 + Math.random() * 70;
    });
    start = end;
  }

  let isFalling = true;
  let isLying = false;
  let began = performance.now();
  /** How much of the fall is done, for turning round half way. */
  let fallen = 0;

  return {
    turn: (isOn) => {
      const length = isOn ? RISE_MS : FALL_MS;
      const done = fallen > 0 && fallen < 1 ? (isOn ? 1 - fallen : fallen) : 0;
      began = performance.now() - done * length;
      isFalling = !isOn;
      isLying = false;
    },
    isRising: () => !isFalling && performance.now() - began < RISE_MS,
    lieStill: () => {
      isLying = true;
      fallen = 1;
    },
    draw: (live, lamps, now) => {
      const time = Math.max(0, now - began);
      if (!isLying && isFalling && time >= FALL_MS) {
        isLying = true;
        fallen = 1;
      }
      if (!isLying && !isFalling && time >= RISE_MS) {
        if (time > RISE_MS + LONGEST_WAIT_MS || live.some((lamp) => readLevel(lamp) >= LEAST_LEVEL)) {
          lamps.set(live);
          return "over";
        }
        lamps.set(picture);
        return "moving";
      }

      lamps.fill(DARK);
      if (isLying) {
        for (const index of lit) lamps[restingPlace[index]!] = dimLamp(picture[index]!, EMBER);
        return "still";
      }

      fallen = isFalling ? clamp(time / FALL_MS, 0.01) : Math.min(0.99, 1 - time / RISE_MS);
      const background = isFalling ? 1 - time / 160 : clamp((time - 300) / 240);
      if (background > 0) {
        for (let index = 0; index < LAMP_COUNT; index++) {
          if (!isLit[index]) lamps[index] = dimLamp(picture[index]!, background);
        }
      }
      const cooled = clamp((time - 330) / 290);
      for (const index of lit) {
        const x = index % PANEL_SIZE;
        const y = Math.floor(index / PANEL_SIZE);
        const toX = (restingPlace[index]! % PANEL_SIZE) - x;
        const toY = Math.floor(restingPlace[index]! / PANEL_SIZE) - y;
        const moment = isFalling
          ? clamp((time - fallsAfter[index]!) / fallsFor[index]!)
          : clamp((time - risesAfter[index]!) / 330);
        // It slides evenly and falls faster and faster; thrown up, it slows down as it gets there
        const across = isFalling ? moment : 1 - moment;
        const down = across * across;
        const heat = isFalling ? 1 - cooled * moment : Math.min(1, moment * 2.4);
        const at = Math.round(y + toY * down) * PANEL_SIZE + Math.round(x + toX * across);
        lamps[at] = dimLamp(picture[index]!, EMBER + (1 - EMBER) * heat);
      }
      return "moving";
    },
  };
};

/** The places of the embers in the dune, from the lowest row up. It leans to the left, where the panel was tipped. */
const layDune = (height: number): number[] => {
  const cells: number[] = [];
  const surface = (x: number) => (21 - 17 * ((x - 20) / 44) ** 2) * height;
  for (let row = 0; row < 21; row++) {
    for (let x = 0; x < PANEL_SIZE; x++) if (surface(x) > row) cells.push((PANEL_SIZE - 1 - row) * PANEL_SIZE + x);
  }
  return cells;
};

const ROLL_MS = 450;
const ROLL_STEPS = 27;

/** Works out the ball rolling down the tilted tray: gravity along the slope, then a knock and a bounce at the end. */
const workOutRoll = (from: number, to: number): { path: number[]; tilts: number[] } => {
  const way = Math.sign(to - from);
  const path: number[] = [];
  const tilts: number[] = [];
  let at = from;
  let speed = 0;
  let tilt = 0;
  let turning = 0;
  let hasKnocked = false;
  const seconds = 1 / 480;

  for (let step = 0; step <= ROLL_STEPS; step++) {
    path.push(at);
    tilts.push(tilt);
    for (let part = 0; part < 8; part++) {
      turning += (((hasKnocked ? 0 : way * 15) - tilt) * 1_500 - turning * (hasKnocked ? 34 : 60)) * seconds;
      tilt += turning * seconds;
      speed += (way * (hasKnocked ? 700 : Math.abs(tilt) * 95) - speed * 2) * seconds;
      at += speed * seconds;
      if ((at - to) * way > 0) {
        at = to;
        if (!hasKnocked) turning += way * 130;
        hasKnocked = true;
        speed *= -0.3;
      }
    }
  }
  path[ROLL_STEPS] = to;
  tilts[ROLL_STEPS] = 0;
  return { path, tilts };
};

/** Rolls the ball of a switch to its other end. Returns the way to stop it. */
export const rollBall = (tray: Element, ball: Element, from: number, to: number): (() => void) => {
  const { path, tilts } = workOutRoll(from, to);
  const animations = [
    ball.animate(path.map((x) => ({ transform: `translateX(${x.toFixed(2)}px)` })), ROLL_MS),
    tray.animate(tilts.map((tilt) => ({ transform: `rotate(${tilt.toFixed(2)}deg)` })), ROLL_MS),
  ];
  return () => animations.forEach((animation) => animation.cancel());
};
