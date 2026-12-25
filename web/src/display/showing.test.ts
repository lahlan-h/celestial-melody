import { expect, test } from "vitest";

import { findScheduleEntry, isDisplayOn } from "./showing";

const OFF_AT_NIGHT = { from: "22:30", to: "07:00", show: "off", brightness: 60 } as const;

test("the first entry that covers the time is in force, across midnight too", () => {
  const evening = { from: "18:00", to: "23:00", show: "photos", brightness: 60 } as const;
  const entries = [OFF_AT_NIGHT, evening];
  expect(findScheduleEntry(entries, "22:45")).toBe(OFF_AT_NIGHT);
  expect(findScheduleEntry(entries, "06:59")).toBe(OFF_AT_NIGHT);
  expect(findScheduleEntry(entries, "07:00")).toBeUndefined();
  expect(findScheduleEntry(entries, "18:00")).toBe(evening);
});

test.each([
  ["showing something", { showing: "photos", because: "chosen" }, "on", true],
  ["just switched off", { showing: "photos", because: "chosen" }, "off", false],
  ["just switched on", { showing: "off", because: "power" }, "on", true],
  ["off on the schedule", { showing: "off", because: "schedule" }, "on", false],
  ["off to cool down", { showing: "off", because: "heat" }, "on", false],
] as const)("whether the display is on: %s", (_, display, power, isOn) => {
  expect(isDisplayOn(display, { power })).toBe(isOn);
});
