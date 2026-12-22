import { expect, test } from "vitest";

import { formatInterval, listIntervals } from "./intervals";

test.each([
  [5, "5 seconds"],
  [60, "1 minute"],
  [90, "1 minute 30 seconds"],
  [900, "15 minutes"],
  [3_600, "1 hour"],
])("%i seconds are written %j", (seconds, written) => expect(formatInterval(seconds)).toBe(written));

test("an interval that is not one of the stops is added in its place", () => {
  expect(listIntervals(30)).not.toContain(90);
  const stops = listIntervals(90);
  expect(stops.slice(stops.indexOf(60), stops.indexOf(120) + 1)).toEqual([60, 90, 120]);
});
