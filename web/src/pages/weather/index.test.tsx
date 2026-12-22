import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { StatusProvider } from "../../api/status";
import type { Weather as WeatherReport } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { readSheets } from "../../router/history";
import { click, fakeDisplay, render, settle } from "../../test/setup";
import Weather from ".";

const TOKYO = { name: "Tokyo", region: "", country: "Japan", latitude: 35.7, longitude: 139.7, timezone: "Asia/Tokyo" };
const EMPTY: WeatherReport = {
  place: TOKYO, units: "celsius", wind_unit: "km/h", fetched_at: null, stale: false,
  error: "", current: null, hourly: [], daily: [],
};
const DAY = { condition: "clear", high: 9.6, low: 1, precipitation_chance: 5 } as const;
const FORECAST: WeatherReport = {
  ...EMPTY,
  fetched_at: "2026-12-22T09:05:00+09:00",
  current: {
    condition: "clear", is_day: true, description: "Clear sky", temperature: 8, feels_like: 6, humidity: 40, wind_speed: 5,
  },
  hourly: ["09", "10", "11", "12", "13"].map((hour) => ({
    time: `2026-12-22T${hour}:00:00+09:00`, condition: "clear", is_day: true, temperature: Number(hour) - 1, precipitation_chance: 0,
  })),
  daily: [
    { ...DAY, date: "2026-12-22", sunrise: "2026-12-22T06:47:00+09:00", sunset: "2026-12-22T16:32:00+09:00" },
    { ...DAY, date: "2026-12-23", sunrise: null, sunset: null },
  ],
};

const read = () => document.body.textContent;
const readSentence = () => document.querySelector("h1")!.textContent;

const open = async (report: WeatherReport, isClockSet = true) => {
  fakeDisplay(({ path }) => {
    if (path === "/api/weather") return { body: report };
    if (path === "/api/status") return { body: { time: { synced: isClockSet } } };
    return { body: path === "/api/settings" ? { clock: { twenty_four_hour: true } } : {} };
  });
  await render(
    <StatusProvider>
      <Weather />
    </StatusProvider>,
  );
  await settle();
};

const slideTo = (hour: number) =>
  act(async () => {
    const slider = document.querySelector<HTMLInputElement>("input[type=range]")!;
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(slider, String(hour));
    slider.dispatchEvent(new Event("input", { bubbles: true }));
  });

beforeEach(() => {
  clearResources();
  vi.spyOn(Date, "now").mockReturnValue(Date.parse("2026-12-22T09:15:00+09:00"));
  return () => vi.restoreAllMocks();
});

test("without a place the page asks for one", async () => {
  await open({ ...EMPTY, place: null });
  expect(readSentence()).toBe("Where is the display? Choose a place to see its weather.");
  expect(read()).toContain("Choose a place");
});

test("a place whose weather is on its way is not an error", async () => {
  await open(EMPTY);
  expect(readSentence()).toBe("Getting the weather for Tokyo.");
});

test("a place whose weather could not be fetched says why", async () => {
  await open({ ...EMPTY, error: "The weather service is busy." });
  expect(readSentence()).toBe("There is no weather yet for Tokyo.");
  expect(read()).toContain("The weather service is busy.");
});

test("a forecast that has run out says so", async () => {
  await open({ ...EMPTY, fetched_at: "2026-12-14T09:05:00+09:00", stale: true });
  expect(readSentence()).toBe("There is no newer weather for Tokyo.");
  expect(read()).toContain("Last updated 8 days ago.");
});

test("a forecast that the display cannot date, because its clock is not set, is not said to have run out", async () => {
  await open({ ...EMPTY, fetched_at: "2026-12-20T09:05:00+09:00", stale: true }, false);
  expect(readSentence()).toBe("There is no newer weather for Tokyo.");
  expect(read()).toContain("The display's clock isn't set yet");
  expect(read()).not.toContain("has run out");
  expect(read()).toContain("Last updated 2 days ago.");
});

test("the slider looks ahead hour by hour, and the page says what it finds", async () => {
  await open(FORECAST);
  expect(readSentence()).toBe("8° and clear in Tokyo. Up to 10° today, and dry.");
  await slideTo(4);
  expect(readSentence()).toBe("Today at 13:00, 12° and clear in Tokyo.");
  expect(document.querySelector("input")!.getAttribute("aria-valuetext")).toContain("Today at 13:00");
  await slideTo(0);
  expect(readSentence()).toMatch(/^8° and clear/);
});

test("a day says more when it is tapped, in the place's own times, and nothing of a sun that does not set", async () => {
  await open(FORECAST);
  expect(read()).not.toContain("Sunrise");
  const days = [...document.querySelectorAll<HTMLElement>("li button")];
  await act(async () => days[0]!.click());
  expect(read()).toContain("Down to 1°. 5% chance of rain. Sunrise 06:47, sunset 16:32.");
  await act(async () => days[1]!.click());
  expect(read()).not.toContain("Sunrise");
  expect(days.map((day) => day.getAttribute("aria-expanded"))).toEqual(["false", "true"]);
});

test("the place in the sentence opens its sheet", async () => {
  await open(FORECAST);
  await click("Tokyo.");
  expect(readSheets()).toEqual([{ name: "place", details: {} }]);
});
