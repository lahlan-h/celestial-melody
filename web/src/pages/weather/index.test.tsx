import { beforeEach, expect, test } from "vitest";

import { StatusProvider } from "../../api/status";
import type { Weather as WeatherReport } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { fakeDisplay, render, settle } from "../../test/setup";
import Weather from ".";

const TOKYO = { name: "Tokyo", region: "", country: "Japan", latitude: 35.7, longitude: 139.7, timezone: "Asia/Tokyo" };
const EMPTY: WeatherReport = {
  place: TOKYO, units: "celsius", temperature_unit: "°C", wind_unit: "km/h", fetched_at: null, stale: false,
  error: "", current: null, hourly: [], daily: [],
};

const open = async (report: WeatherReport, isTwentyFourHour = true) => {
  fakeDisplay(({ path }) => {
    if (path === "/api/weather") return { body: report };
    return { body: path === "/api/settings" ? { clock: { twenty_four_hour: isTwentyFourHour } } : {} };
  });
  await render(
    <StatusProvider>
      <Weather />
    </StatusProvider>,
  );
  await settle();
  return document.body.textContent;
};

beforeEach(() => clearResources());

test("without a place the page invites the owner to choose one", async () => {
  expect(await open({ ...EMPTY, place: null })).toContain("Choose a place");
});

test("a place whose weather is on its way is not an error", async () => {
  expect(await open(EMPTY)).toContain("Getting the weather");
});

test("a place whose weather could not be fetched says why", async () => {
  expect(await open({ ...EMPTY, error: "The weather service is busy." })).toContain("The weather service is busy.");
});

test("times are the place's own, whatever zone the phone is in, and a day without a sunset has none", async () => {
  const day = { condition: "clear", high: 9.6, low: 1, precipitation_chance: 5 } as const;
  const text = await open({
    ...EMPTY,
    fetched_at: new Date().toISOString(),
    hourly: ["09", "10"].map((hour) => ({
      time: `2026-12-22T${hour}:00:00+09:00`, condition: "clear", is_day: true, temperature: 8, precipitation_chance: 0,
    })),
    daily: [
      { ...day, date: "2026-12-22", sunrise: "2026-12-22T06:47:00+09:00", sunset: "2026-12-22T16:32:00+09:00" },
      { ...day, date: "2026-12-23", sunrise: null, sunset: null },
    ],
  });
  expect(text).toContain("10:00");
  expect(text).toContain("Sunrise 06:47 · Sunset 16:32");
  expect(text!.match(/Sunrise/g)).toHaveLength(1);
  expect(text).toContain("Updated just now");
});
