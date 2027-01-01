import { expect, test } from "vitest";

import type { Settings, Status } from "../../api/types";
import { describeTrouble } from "./trouble";

const WELL = {
  storage: { read_only: false },
  panel: { connected: true, simulated: false },
  thermal: { stage: "normal", brightness_cap_percent: 100 },
  device: { under_voltage: { value: false } },
  network: { online: true, internet: true },
  updater: { status: { phase: "checking" } },
  time: { synced: true },
  display: { showing: "planets", between: "" },
} as unknown as Status;

const SETTINGS = { schedule: { enabled: true, entries: [] }, photos: { overlay: "none" } } as unknown as Settings;

// On the home Wi-Fi, which goes on when the connection behind it fails
const OFFLINE = { network: { online: true, internet: false } };

test.each([
  [{}, null],
  [{ ...OFFLINE, updater: { status: { phase: "downloading" } } }, "Installing an update"],
  [{ ...OFFLINE, panel: { connected: false, simulated: false } }, "The panel isn't answering"],
  [{ ...OFFLINE, storage: { read_only: true } }, "can't use its memory card, so it can't keep what you change"],
  [{ ...OFFLINE, device: { under_voltage: { value: true } } }, "power supply is too weak"],
  [OFFLINE, "can't reach the internet"],
  [{ updater: { status: { phase: "reverting" } } }, "Going back to the version before"],
  [{ ...OFFLINE, time: { synced: false } }, "The clock isn't set yet, so the display doesn't follow its schedule."],
  [{ storage: { read_only: true }, time: { synced: false } }, "can't use its memory card"],
  [{ thermal: { stage: "dimming", brightness_cap_percent: 40 } }, "stays at 40% or less"],
  [{ panel: { connected: false, simulated: true }, device: { under_voltage: { unavailable: "no" } } }, null],
])("%j", (change, words) => {
  const trouble = describeTrouble({ ...WELL, ...change } as Status, SETTINGS);
  if (words === null) expect(trouble).toBeNull();
  else expect(trouble).toContain(words);
});

test.each([
  ["planets", "", "none", true],
  ["photos", "", "clock", true],
  ["photos", "", "none", false],
  ["photos", "planets", "none", true],
  ["photos", "weather", "clock", false],
  ["weather", "", "clock", false],
  ["now-playing", "", "clock", false],
  ["off", "", "clock", false],
])("without a schedule, a clock that isn't set is said to show as dashes only where there is a time: %s %s %s", (showing, between, overlay, hasTime) => {
  const status = { ...WELL, time: { synced: false }, display: { showing, between } } as unknown as Status;
  const settings = { schedule: { enabled: false, entries: [] }, photos: { overlay } } as unknown as Settings;
  expect(describeTrouble(status, settings)).toBe(
    `The clock isn't set yet${hasTime ? ", so the display shows dashes for the time" : ""}. It sets itself from the internet.`,
  );
});

test.each([
  ["forest", true],
  ["forest", false],
  ["garden", true],
  ["garden", false],
])("the %s shows dashes only with its clock: %s", (screen, isClockShown) => {
  const status = { ...WELL, time: { synced: false }, display: { showing: screen, between: "" } } as unknown as Status;
  const settings = { schedule: { enabled: false, entries: [] }, [screen]: { clock_shown: isClockShown } } as unknown as Settings;
  expect(describeTrouble(status, settings)?.includes("dashes")).toBe(isClockShown);
});
