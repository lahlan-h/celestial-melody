import { beforeEach, expect, test, vi } from "vitest";

import { PANEL_SIZE } from "../display/previewStream";
import { DARK, LAMP_COUNT, packLamp, readLevel } from "./lamps";
import { makeTip } from "./tip";

const WHITE = packLamp(255, 255, 255);
const litLamps = (lamps: Uint32Array) => [...lamps.keys()].filter((index) => readLevel(lamps[index]!) > 0);

const darkness = () => new Uint32Array(LAMP_COUNT).fill(DARK);
/** A bright bar across the top of the panel. */
const picture = darkness().fill(WHITE, 0, PANEL_SIZE * 4);

beforeEach(() => void vi.spyOn(performance, "now").mockReturnValue(0));

test("a dark picture has nothing to fall", () => {
  expect(makeTip(darkness())).toBeNull();
});

test("what was lit ends as dim embers at the foot, and stays there", () => {
  const tip = makeTip(picture)!;
  const lamps = darkness();
  expect(tip.draw(darkness(), lamps, 200)).toBe("moving");
  expect(tip.draw(darkness(), lamps, 700)).toBe("still");
  const embers = litLamps(lamps);
  expect(embers.length).toBeGreaterThan(0);
  expect(Math.min(...embers)).toBeGreaterThanOrEqual(PANEL_SIZE * 43);
  expect(Math.max(...embers.map((index) => readLevel(lamps[index]!)))).toBeLessThan(60);
});

test("thrown back, the picture waits for the panel to light up and then gives way to it", () => {
  const tip = makeTip(picture)!;
  const lamps = darkness();
  tip.draw(darkness(), lamps, 700);
  tip.turn(true);
  expect(tip.draw(darkness(), lamps, 300)).toBe("moving");
  expect(tip.draw(darkness(), lamps, 600)).toBe("moving");
  expect(lamps).toEqual(picture);

  const live = darkness().fill(WHITE, 100, 200);
  expect(tip.draw(live, lamps, 700)).toBe("over");
  expect(lamps).toEqual(live);
});

test("a panel that never lights up is shown as it is in the end", () => {
  const tip = makeTip(picture)!;
  const lamps = darkness();
  tip.turn(true);
  expect(tip.draw(darkness(), lamps, 4_000)).toBe("over");
  expect(litLamps(lamps)).toEqual([]);
});
