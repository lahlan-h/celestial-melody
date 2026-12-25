import { expect, test } from "vitest";

import type { ScheduleEntry } from "../../api/types";
import { describeOverlap, describeShow, findEntryProblem, layOutDay } from "./schedule";

const entry = (from: string, to: string, show: ScheduleEntry["show"] = "off", brightness = 60): ScheduleEntry => ({
  from,
  to,
  show,
  brightness,
});

test.each([
  ["22:30", "07:00", null],
  ["09:00", "17:00", null],
  ["00:00", "23:59", null],
  ["", "07:00", "Choose when it starts."],
  ["22:30", "", "Choose when it ends."],
  ["24:00", "07:00", "Choose when it starts."],
  ["9:00", "17:00", "Choose when it starts."],
  ["09:00", "17:60", "Choose when it ends."],
  ["09:00", "09:00", "It has to end at a different time than it starts."],
])("from %j to %j: %j", (from, to, problem) => expect(findEntryProblem({ from, to })).toBe(problem));

test.each<[string, ScheduleEntry[], string | null]>([
  ["entries that only touch do not overlap", [entry("08:00", "12:00"), entry("12:00", "13:00")], null],
  [
    "an entry loses the part that one above it covers",
    [entry("22:30", "07:00"), entry("18:00", "23:00")],
    "Not used from 22:30 to 23:00: an entry above it covers that.",
  ],
  [
    "the overlap is found after midnight too",
    [entry("01:00", "02:00"), entry("22:00", "06:00")],
    "Not used from 01:00 to 02:00: an entry above it covers that.",
  ],
  [
    "an overlap across midnight is one stretch",
    [entry("23:00", "01:00"), entry("22:00", "06:00")],
    "Not used from 23:00 to 01:00: an entry above it covers that.",
  ],
  [
    "each stretch is named",
    [entry("07:00", "08:00"), entry("12:00", "13:00"), entry("06:00", "18:00")],
    "Not used from 07:00 to 08:00 and 12:00 to 13:00: an entry above it covers that.",
  ],
  [
    "an entry the ones above cover together is never used",
    [entry("22:00", "02:00"), entry("02:00", "07:00"), entry("23:00", "06:00")],
    "Never used: the entries above it cover all of this time.",
  ],
])("%s", (_, entries, sentence) => {
  expect(describeOverlap(entries, entries.length - 1, true)).toBe(sentence);
});

test("the entry higher in the list loses nothing", () => {
  expect(describeOverlap([entry("22:30", "07:00"), entry("18:00", "23:00")], 0, true)).toBeNull();
});

test("a day is cut at midnight, and the entry higher in the list lies on top", () => {
  expect(layOutDay([entry("22:30", "07:00"), entry("06:00", "09:00", "weather", 20), entry("18:00", "00:00")])).toEqual([
    { from: 18 * 60, to: 24 * 60, show: "off", brightness: 60 },
    { from: 6 * 60, to: 9 * 60, show: "weather", brightness: 20 },
    { from: 0, to: 7 * 60, show: "off", brightness: 60 },
    { from: 22 * 60 + 30, to: 24 * 60, show: "off", brightness: 60 },
  ]);
});

test("what an entry shows is said with its brightness, which nothing has none of", () => {
  expect(describeShow({ show: "planets", brightness: 20 })).toBe("Planets at 20% brightness");
  expect(describeShow({ show: "off", brightness: 20 })).toBe("Off");
});
