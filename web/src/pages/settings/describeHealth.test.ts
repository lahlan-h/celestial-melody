import { expect, test } from "vitest";

import type { Status } from "../../api/types";
import { describeHealth } from "./describeHealth";

const WELL = {
  storage: { read_only: false },
  panel: { connected: true, simulated: false },
  thermal: { stage: "normal", brightness_cap_percent: 100, panel_off: false },
  device: { under_voltage: { value: false } },
  network: { online: true, internet: true },
  time: { synced: true },
} as unknown as Status;

const describe = (change: object, stale = false) => describeHealth({ ...WELL, ...change } as Status, { stale }).sentence;

test("a display with nothing wrong is working, also before its weather is known", () => {
  expect(describe({})).toBe("Everything is working.");
  expect(describeHealth(WELL, undefined).sentence).toBe("Everything is working.");
});

test.each([
  [{ storage: { read_only: true } }, "The display can't use its memory card."],
  [{ panel: { connected: false, simulated: false } }, "The panel isn't answering."],
  [{ thermal: { panel_off: true } }, "The display is cooling down."],
  [{ device: { under_voltage: { value: true } } }, "The display's power supply is too weak."],
  [{ network: { online: true, internet: false } }, "Everything works, but the display has no internet."],
  [{ time: { synced: false } }, "Everything works, but the clock isn't set yet."],
  [{ thermal: { stage: "dimming", brightness_cap_percent: 50 } }, "Everything works, but the display is warm."],
])("%j is said, ahead of old weather", (change, sentence) => expect(describe(change, true)).toBe(sentence));

// Some changes show and are lost at the next start, others are refused, so it must promise neither
test("a card that cannot be used is said to keep nothing that is changed", () => {
  const { advice } = describeHealth({ ...WELL, storage: { read_only: true } } as unknown as Status, { stale: false });
  expect(advice).toBe("So it can't keep what you change.");
});

test("a simulated panel and a reading that is missing are no trouble", () => {
  expect(
    describe({ panel: { connected: false, simulated: true }, device: { under_voltage: { unavailable: "no" } } }, true),
  ).toBe("Everything works, but the weather is old.");
});
