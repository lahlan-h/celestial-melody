import { expect, test } from "vitest";

import type { DailyWeather, HourlyWeather } from "../../api/types";
import { createOutlook, createSunDay, findHour, HOUR_MS, readHeight, readReach, toMoment, toShare } from "./outlook";

const FIRST = Date.parse("2026-12-22T15:00:00+11:00");
const MINUTE_MS = HOUR_MS / 60;

const makeHours = (count: number): HourlyWeather[] =>
  Array.from({ length: count }, (_, index) => ({
    time: `${new Date(FIRST + (index + 11) * HOUR_MS).toISOString().slice(0, 19)}+11:00`,
    condition: "clear",
    is_day: true,
    temperature: 20,
    precipitation_chance: 0,
  }));

const makeDay = (date: string, sunrise: string | null, sunset: string | null): DailyWeather => ({
  date,
  condition: "clear",
  high: 28,
  low: 14,
  precipitation_chance: 0,
  sunrise: sunrise && `${date}T${sunrise}:00+11:00`,
  sunset: sunset && `${date}T${sunset}:00+11:00`,
});

test("the look ahead goes from now to the last hour that is known", () => {
  const outlook = createOutlook(makeHours(24), FIRST + 20 * MINUTE_MS);
  expect(outlook.start).toBe(FIRST + 20 * MINUTE_MS);
  expect(outlook.end).toBe(FIRST + 23 * HOUR_MS);
  expect(toShare(outlook, outlook.start)).toBe(0);
  expect(toShare(outlook, outlook.end)).toBe(1);
});

test("a phone whose clock is wrong starts within the display's present hour", () => {
  expect(createOutlook(makeHours(24), FIRST - 5 * HOUR_MS).start).toBe(FIRST);
  expect(createOutlook(makeHours(24), FIRST + 5 * HOUR_MS).start).toBe(FIRST + HOUR_MS);
});

test("a forecast with one hour left still has a length", () => {
  const outlook = createOutlook(makeHours(1), FIRST + 20 * MINUTE_MS);
  expect(outlook.end - outlook.start).toBe(HOUR_MS);
  expect(findHour(outlook, outlook.end)).toBe(outlook.hours[0]);
});

test("a finger near now means now, and one past the end means the end", () => {
  const outlook = createOutlook(makeHours(24), FIRST);
  expect(toMoment(outlook, -0.2)).toBeNull();
  expect(toMoment(outlook, 0.4 / 23)).toBeNull();
  expect(toMoment(outlook, 0.5)).toBe(FIRST + 11.5 * HOUR_MS);
  expect(toMoment(outlook, 1.3)).toBe(outlook.end);
});

test("a moment belongs to the nearest hour, also over a gap", () => {
  const hours = makeHours(5);
  const outlook = createOutlook([hours[0]!, hours[1]!, hours[4]!], FIRST);
  expect(findHour(outlook, FIRST + 29 * MINUTE_MS)).toBe(hours[0]);
  expect(findHour(outlook, FIRST + 30 * MINUTE_MS)).toBe(hours[1]);
  expect(findHour(outlook, FIRST + 3 * HOUR_MS)).toBe(hours[4]);
});

test("the sun is on the horizon when it rises and sets, highest between, and below at night", () => {
  const days = [makeDay("2026-12-22", "05:54", "20:42"), makeDay("2026-12-23", "05:55", "20:43")].map((day) =>
    createSunDay(day, [], 145),
  );
  const heightAt = (time: string) => readHeight(days, Date.parse(`${time}:00+11:00`));
  expect(heightAt("2026-12-22T05:54")).toBeCloseTo(0);
  expect(heightAt("2026-12-22T20:42")).toBeCloseTo(0);
  expect(heightAt("2026-12-23T05:55")).toBeCloseTo(0);
  expect(heightAt("2026-12-22T13:18")).toBeCloseTo(readReach(days), 1);
  expect(heightAt("2026-12-23T01:00")).toBeLessThan(0);
});

test("near the poles the sun stays up all day or down all day", () => {
  const day = makeDay("2026-12-22", null, null);
  const [hour] = makeHours(1);
  const heightsOf = (isDay: boolean) => {
    const days = [createSunDay(day, [{ ...hour!, is_day: isDay }], 150)];
    return Array.from({ length: 24 }, (_, index) => readHeight(days, FIRST + index * HOUR_MS));
  };
  expect(Math.min(...heightsOf(true))).toBeGreaterThanOrEqual(0);
  expect(Math.max(...heightsOf(false))).toBeLessThanOrEqual(0);
});
