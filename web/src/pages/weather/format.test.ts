import { expect, test } from "vitest";

import { describeAge, describeStaleness, formatDegrees, formatWind, nameDay } from "./format";

const NOW = new Date("2026-12-22T12:00:00Z");

test.each([
  [21.4, "21°"],
  [70.5, "71°"],
  [-0.4, "0°"],
  [-12.6, "-13°"],
])("%d degrees are written %j", (temperature, written) => expect(formatDegrees(temperature)).toBe(written));

test.each([
  [12, "km/h", 270, "12 km/h from the west"],
  [7, "mph", 359, "7 mph from the north"],
  [7, "mph", 22, "7 mph from the north"],
  [7, "mph", 23, "7 mph from the north-east"],
  [0, "km/h", 90, "Calm"],
])("a wind of %i %s from %i degrees is %j", (speed, unit, direction, written) =>
  expect(formatWind(speed, unit, direction)).toBe(written));

test("days are named by their date, whatever the phone's zone", () => {
  expect(nameDay("2026-12-22", 0)).toBe("Today");
  expect(nameDay("2026-12-23", 1)).toBe("Tomorrow");
  expect(nameDay("2026-12-24", 2)).toBe("Thursday");
});

test("the age is written from the moment the display fetched the weather", () => {
  expect(describeAge("2026-12-22T22:53:00+11:00", NOW)).toBe("Updated 7 minutes ago");
});

test("only stale weather is warned about, with the reason where there is one", () => {
  const fetched = { fetched_at: "2026-12-22T09:00:00Z", error: "Couldn't reach the weather service." };
  expect(describeStaleness({ ...fetched, stale: false }, NOW)).toBeNull();
  expect(describeStaleness({ ...fetched, stale: true }, NOW)).toEqual({
    title: "Updated 3 hours ago, so this may be out of date",
    text: "Couldn't reach the weather service. The display keeps trying by itself.",
  });
  expect(describeStaleness({ ...fetched, error: "", stale: true }, NOW)?.text).toMatch(/^The display hasn't been able/);
});
