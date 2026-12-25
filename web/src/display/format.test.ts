import { expect, test } from "vitest";

import { describeSignal, formatAgo, formatBytes, formatDuration, formatInterval, formatReading, formatTime } from "./format";

test.each([
  ["00:05", "12:05\u00a0am"],
  ["07:00", "7\u00a0am"],
  ["12:00", "12\u00a0pm"],
  ["22:30", "10:30\u00a0pm"],
])("%s is %s on a 12-hour clock", (time, written) => {
  expect(formatTime(time, false)).toBe(written);
  expect(formatTime(time, true)).toBe(time);
});

test.each([
  [59, "Less than a minute"],
  [60, "1 minute"],
  [3_600, "1 hour"],
  [7_260, "2 hours 1 minute"],
  [86_399, "23 hours 59 minutes"],
  [273_900, "3 days 4 hours"],
])("%i seconds are written %j", (seconds, written) => expect(formatDuration(seconds)).toBe(written));

test.each([
  ["2026-12-22T11:59:30Z", "just now"],
  ["2026-12-22T11:55:00Z", "5 minutes ago"],
  ["2026-12-22T21:00:00+11:00", "2 hours ago"],
  ["2026-12-20T12:00:00Z", "2 days ago"],
  // The display's clock and the phone's need not agree to the second
  ["2026-12-22T12:00:10Z", "just now"],
])("%s was %s", (at, written) => expect(formatAgo(at, new Date("2026-12-22T12:00:00Z"))).toBe(written));

test("sizes are written in the unit that suits them", () => {
  expect(formatBytes(212 * 1024 ** 2)).toBe("212 MB");
  expect(formatBytes(24.13 * 1024 ** 3)).toBe("24.1 GB");
});

test("a metric that could not be read is not shown as a number", () => {
  expect(formatReading({ unavailable: "no sensor" }, String)).toBe("Not available");
  expect(formatReading({ value: 0 }, String)).toBe("0");
});

test("a signal is put into words", () => {
  expect([-50, -65, -75, -90].map(describeSignal)).toEqual(["Strong", "Good", "Weak", "Very weak"]);
});

test.each([
  [30, "30 seconds"],
  [60, "minute"],
  [90, "90 seconds"],
  [300, "5 minutes"],
  [3_600, "hour"],
])("a photo every %i seconds is one every %s", (seconds, words) => expect(formatInterval(seconds)).toBe(words));
