import { act, useState } from "react";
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

const PREVIEW_PATH = "/api/display/forecast-preview";

const read = () => document.body.textContent;
const readSentence = () => document.querySelector("h1")!.textContent;

let leavePage: () => Promise<void>;

const Page = () => {
  const [isOpen, setIsOpen] = useState(true);
  leavePage = () => act(async () => setIsOpen(false));
  return isOpen && <Weather />;
};

/** Opens the page, and returns what the display is told to preview: the entry, or null for the end of it. */
const open = async (report: WeatherReport, isClockSet = true, refusal?: number) => {
  const requests = fakeDisplay(({ path }) => {
    if (path === PREVIEW_PATH && refusal) return { status: refusal, body: { error: "There is no such hour ahead." } };
    if (path === "/api/weather") return { body: report };
    if (path === "/api/status") return { body: { time: { synced: isClockSet } } };
    return { body: path === "/api/settings" ? { clock: { twenty_four_hour: true } } : {} };
  });
  await render(
    <StatusProvider>
      <Page />
    </StatusProvider>,
  );
  await settle();
  return () =>
    requests.filter(({ path }) => path === PREVIEW_PATH).map(({ method, body }) => (method === "PUT" ? body : null));
};

const tapDay = (index: number) =>
  act(async () => document.querySelectorAll<HTMLElement>("li button")[index]!.click());
const toHour = (hour: number) => ({ hour: `2026-12-22T${hour}:00:00+09:00` });
const TOMORROW = { day: "2026-12-23" };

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

test("the panel previews the hour that is looked at, and not the present one", async () => {
  const told = await open(FORECAST);
  expect(told()).toEqual([]);
  await slideTo(1);
  await slideTo(4);
  expect(told()).toEqual([toHour(10), toHour(13)]);
  await slideTo(0);
  expect(told()).toEqual([toHour(10), toHour(13), null]);
});

test("the way back to now ends the preview at once, and the hours the sun passes on it are not previewed", async () => {
  const told = await open(FORECAST);
  await slideTo(4);
  // The times that jsdom gives its frames are on another clock than performance.now
  vi.stubGlobal("requestAnimationFrame", (step: FrameRequestCallback) => setTimeout(() => step(performance.now()), 16));
  await click("Back to now");
  expect(told()).toEqual([toHour(13), null]);
  expect(read()).toContain("Back to now");
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 500))));
  expect(read()).not.toContain("Back to now");
  expect(told()).toEqual([toHour(13), null]);
});

test("the panel previews a day while it is open, and never today", async () => {
  const told = await open(FORECAST);
  await tapDay(0);
  expect(told()).toEqual([]);
  await tapDay(1);
  expect(told()).toEqual([TOMORROW]);
  await tapDay(1);
  expect(told()).toEqual([TOMORROW, null]);
  await tapDay(1);
  await tapDay(0);
  expect(told()).toEqual([TOMORROW, null, TOMORROW, null]);
});

test("of an hour and a day the panel previews what was touched last, and the hour again once the day is closed", async () => {
  const told = await open(FORECAST);
  await slideTo(2);
  await tapDay(1);
  await slideTo(3);
  expect(told()).toEqual([toHour(11), TOMORROW, toHour(12)]);
  await tapDay(1);
  expect(told()).toEqual([toHour(11), TOMORROW, toHour(12)]);
  await tapDay(1);
  await tapDay(1);
  expect(told()).toEqual([toHour(11), TOMORROW, toHour(12), TOMORROW, toHour(12)]);
});

test("going back to now ends the preview although a day is still open", async () => {
  const told = await open(FORECAST);
  await tapDay(1);
  await slideTo(2);
  await slideTo(0);
  expect(told()).toEqual([TOMORROW, toHour(11), null]);
});

test("leaving the page ends the preview", async () => {
  const told = await open(FORECAST);
  await slideTo(2);
  await leavePage();
  expect(told()).toEqual([toHour(11), null]);
});

test("leaving the page without having looked ahead sends nothing", async () => {
  const told = await open(FORECAST);
  await leavePage();
  expect(told()).toEqual([]);
});

test("an old forecast, which is all there is without the internet, is previewed too", async () => {
  const told = await open({ ...FORECAST, stale: true, error: "Couldn't reach the weather service." });
  await slideTo(2);
  expect(told()).toEqual([toHour(11)]);
});

test("a preview that is refused changes nothing on the page", async () => {
  const told = await open(FORECAST, true, 409);
  await slideTo(4);
  expect(readSentence()).toBe("Today at 13:00, 12° and clear in Tokyo.");
  expect(read()).not.toContain("no such hour");
  await slideTo(3);
  expect(told()).toEqual([toHour(13), toHour(12)]);
});
