import { expect, test } from "vitest";

import type { Status } from "../../api/types";
import { describeHealth } from "./describeHealth";

const WELL = {
  storage: { read_only: false },
  panel: { connected: true, simulated: false },
  thermal: { panel_off: false },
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
])("%j is said, ahead of old weather", (change, sentence) => expect(describe(change, true)).toBe(sentence));

// Some changes it refuses at once, others it takes and loses, so it must promise neither
test("a card that cannot be used is said to lose what is changed", () => {
  const { advice } = describeHealth({ ...WELL, storage: { read_only: true } } as unknown as Status, { stale: false });
  expect(advice).toBe("It forgets what you change, at the latest when it is unplugged.");
});

test("a simulated panel and a reading that is missing are no trouble", () => {
  expect(
    describe({ panel: { connected: false, simulated: true }, device: { under_voltage: { unavailable: "no" } } }, true),
  ).toBe("Everything works, but the weather is old.");
});
