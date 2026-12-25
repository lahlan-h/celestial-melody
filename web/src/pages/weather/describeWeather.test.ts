import { expect, test } from "vitest";

import type { HourlyWeather, Weather } from "../../api/types";
import { describeAge, describeAhead, describeChance, describeNow, describeOld, formatDegrees, nameDay } from "./describeWeather";

const makeHour = (time: string, change: Partial<HourlyWeather> = {}): HourlyWeather => ({
  time: `${time}:00+11:00`,
  condition: "clear",
  is_day: true,
  temperature: 20,
  precipitation_chance: 0,
  ...change,
});

const makeReport = (change: Partial<Weather> = {}): Weather => ({
  place: { name: "Melbourne", region: "Victoria", country: "Australia", latitude: -37.8, longitude: 145, timezone: "Australia/Melbourne" },
  units: "celsius",
  wind_unit: "km/h",
  fetched_at: "2026-12-22T09:10:00+11:00",
  stale: false,
  error: "",
  current: {
    condition: "clear", is_day: true, description: "Clear sky", temperature: 21.4, feels_like: 20.1, humidity: 55, wind_speed: 12,
  },
  hourly: [makeHour("2026-12-22T09:00"), makeHour("2026-12-22T18:00"), makeHour("2026-12-23T07:00", { precipitation_chance: 90 })],
  daily: [
    { date: "2026-12-22", condition: "clear", high: 28, low: 14, precipitation_chance: 0, sunrise: null, sunset: null },
  ],
  ...change,
});

test.each([
  [21.4, "21°"],
  [70.5, "71°"],
  [-0.4, "0°"],
  [-12.6, "-13°"],
])("%d degrees are written %j", (temperature, written) => expect(formatDegrees(temperature)).toBe(written));

test("days are named by their date, whatever the phone's zone", () => {
  expect(nameDay("2026-12-24")).toBe("Thursday");
});

test("in the morning the sentence is about the rest of today", () => {
  expect(describeNow(makeReport())).toEqual({
    opening: "21° and clear",
    closing: "Up to 28° today, and dry.",
    note: "Feels like 20°. Humidity 55%, wind 12\u00a0km/h.",
  });
});

test("from the afternoon on it is about the night, until six in the morning", () => {
  const hourly = [
    makeHour("2026-12-22T15:00"),
    makeHour("2026-12-23T04:00", { temperature: 13, precipitation_chance: 45, condition: "rain" }),
    makeHour("2026-12-23T06:00", { temperature: 9, precipitation_chance: 90 }),
  ];
  expect(describeNow(makeReport({ hourly })).closing).toBe("Down to 13° overnight, and maybe rain.");
});

test("what falls is rain or snow, and a day it falls on is not called dry", () => {
  const current = makeReport().current!;
  const snowy = [makeHour("2026-12-22T09:00", { condition: "snow", precipitation_chance: 70 })];
  expect(describeNow(makeReport({ hourly: snowy })).closing).toBe("Up to 28° today, and likely snow.");
  const wet = makeReport({ current: { ...current, condition: "rain", temperature: 30, wind_speed: 0 } });
  expect(describeNow(wet)).toMatchObject({ opening: "30° and raining", closing: "Up to 30° today." });
  expect(describeNow(wet).note).toMatch(/no wind\.$/);
});

test.each([
  ["2026-12-22T15:00", "2026-12-22T17:00", "Today at 5\u00a0pm"],
  ["2026-12-22T15:00", "2026-12-22T21:00", "Tonight at 9\u00a0pm"],
  ["2026-12-22T15:00", "2026-12-23T04:00", "Tonight at 4\u00a0am"],
  ["2026-12-22T15:00", "2026-12-23T05:00", "Tomorrow at 5\u00a0am"],
  ["2026-12-22T02:00", "2026-12-23T01:00", "Tomorrow at 1\u00a0am"],
])("seen from %s, %s is %j", (here, at, when) => {
  const { opening } = describeAhead(makeHour(at), here, false);
  expect(opening).toBe(`${when}, 20° and clear`);
});

test("an hour's chance is written, and a chance of nothing as none", () => {
  expect(describeChance(makeHour("2026-12-22T17:00"))).toBe("No rain");
  expect(describeChance(makeHour("2026-12-22T17:00", { condition: "snow", precipitation_chance: 60 }))).toBe("60% chance of snow");
});

test.each([
  ["2026-12-22T06:40:00+11:00", "The 6\u00a0am forecast", "Last updated at 6:40\u00a0am."],
  ["2026-12-21T22:05:00+11:00", "Yesterday's 10\u00a0pm forecast", "Last updated on Monday at 10:05\u00a0pm."],
  ["2026-12-19T22:05:00+11:00", "Saturday's forecast", "Last updated on Saturday at 10:05\u00a0pm."],
])("a forecast of %s says how old it is in words", (fetchedAt, forecast, age) => {
  const report = makeReport({ fetched_at: fetchedAt, stale: true });
  const now = Date.parse("2026-12-22T09:30:00+11:00");
  expect(describeOld(report, false, now).opening).toBe(`${forecast} says 21° and clear about now`);
  expect(describeAge(report, false, now)).toBe(age);
});

test("the page says why the forecast is old and whether the display still shows it", () => {
  const report = makeReport({ stale: true, error: "Couldn't reach the weather service." });
  const noteAt = (time: string) => describeOld(report, false, Date.parse(`${time}:00+11:00`)).note;
  expect(noteAt("2026-12-22T12:10")).toBe(
    "Couldn't reach the weather service. The display shows this forecast for up to 12 hours, and keeps trying.",
  );
  expect(noteAt("2026-12-22T21:10")).toMatch(/no longer shows this forecast/);
  // Fetched before the display's clock was set
  expect(noteAt("2026-12-22T01:00")).toMatch(/no longer shows this forecast/);
});

test("a fresh forecast says how long ago it came", () => {
  expect(describeAge(makeReport(), false, Date.parse("2026-12-22T09:16:00+11:00"))).toBe("Updated 6 minutes ago.");
});

test("what is falling already is not said to be likely as well", () => {
  const current = { ...makeReport().current!, condition: "drizzle" } as const;
  const sayAhead = (condition: HourlyWeather["condition"]) =>
    describeNow(makeReport({ current, hourly: [makeHour("2026-12-22T09:00", { condition, precipitation_chance: 80 })] })).closing;
  expect(sayAhead("rain")).toBe("Up to 28° today.");
  expect(sayAhead("snow")).toBe("Up to 28° today, and likely snow.");
});
