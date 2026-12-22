import { expect, test } from "vitest";

import type { DisplayStatus, Settings, Status } from "../api/types";
import { describeShowing, findScheduleEntry } from "./describeShowing";

const DISPLAY: DisplayStatus = {
  showing: "photos",
  because: "chosen",
  layout: "photos",
  paused: false,
  photo: { id: "a", album_id: "b", album_name: "Summer" },
  piece: "",
  brightness: 60,
  scene: "",
  scenes: [],
};
const OFF_AT_NIGHT = { from: "22:30", to: "07:00", show: "off" } as const;

const describe = (display: Partial<DisplayStatus>, isTwentyFourHour = true) =>
  describeShowing(
    // 23:15 at the display, whatever the time is at the phone
    { display: { ...DISPLAY, ...display }, time: { now: "2026-12-22T23:15:00+11:00" } as Status["time"] },
    {
      clock: { twenty_four_hour: isTwentyFourHour },
      schedule: { enabled: true, entries: [OFF_AT_NIGHT] },
    } as unknown as Settings,
    display.showing === "now-playing" ? null : undefined,
  );

test.each<[Partial<DisplayStatus>, string, string]>([
  [{}, "Photos · Summer", "The layout you chose."],
  [{ paused: true }, "Photos · Summer", "The slideshow is paused."],
  [{ showing: "off", because: "schedule" }, "Off until 07:00", "The schedule switched it off."],
  [{ showing: "clock-weather", because: "schedule" }, "Clock and weather", "On the schedule until 07:00."],
  [
    { showing: "now-playing", because: "music" },
    "Now playing",
    "Now playing because music started. Photos comes back when it stops.",
  ],
  [
    { showing: "clock-weather", because: "no-photos", photo: null },
    "Clock and weather",
    "Photos needs a photo in rotation, and there is none yet.",
  ],
  [
    { showing: "off", because: "power" },
    "Off",
    "It was switched off by hand, until the schedule's next change.",
  ],
  [
    { showing: "special", because: "special", piece: "birthday" },
    "Birthday rewind",
    "A piece for a special day. Photos comes back when it is over.",
  ],
  [
    { showing: "off", because: "heat" },
    "Off to cool down",
    "The display got too warm. It comes back on by itself.",
  ],
])("%j is described", (display, title, reason) => {
  expect(describe(display)).toEqual({ title, reason });
});

test("times are written as the display's own clock writes them", () => {
  expect(describe({ showing: "off", because: "schedule" }, false).title).toBe("Off until 7:00 am");
});

test("the first entry that covers the time is in force, across midnight too", () => {
  const evening = { from: "18:00", to: "23:00", show: "photos" } as const;
  const entries = [OFF_AT_NIGHT, evening];
  expect(findScheduleEntry(entries, "22:45")).toBe(OFF_AT_NIGHT);
  expect(findScheduleEntry(entries, "06:59")).toBe(OFF_AT_NIGHT);
  expect(findScheduleEntry(entries, "07:00")).toBeUndefined();
  expect(findScheduleEntry(entries, "18:00")).toBe(evening);
});
