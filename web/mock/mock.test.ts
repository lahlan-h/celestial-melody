import { beforeEach, expect, test, vi } from "vitest";

import { booksRoutes } from "../src/pages/books/mock.ts";
import { weatherRoutes } from "../src/pages/weather/mock.ts";
import type { Book, Books, DevSwitches, DisplayStatus, Forests, ReleaseNotes, Settings, Status, Weather } from "../src/api/types.ts";
import { accessRoutes, isLocked } from "./access.ts";
import { artRoutes } from "./frames.ts";
import { matchPath, type MockRequest, type Refusal } from "./http.ts";
import type { Scenario } from "./scenarios.ts";
import { settingsRoutes } from "./settings.ts";
import { statusRoutes } from "./status.ts";
import { createWorld, type World } from "./world.ts";

// The mock is only of use while it answers as the app does. These are the answers it once had wrong.

let world: World;

/** Asks the simulated display. A refusal is thrown. */
const ask = <T>(method: string, path: string, body: Record<string, unknown> = {}): T => {
  for (const route of [...accessRoutes, ...statusRoutes, ...booksRoutes, ...weatherRoutes, ...settingsRoutes, ...artRoutes]) {
    const params = route.method === method ? matchPath(route.path, path) : null;
    if (params) return route.answer({ world, params, body } as unknown as MockRequest).body as T;
  }
  throw new Error(`there is no ${method} ${path}`);
};

const open = (scenario: Partial<Scenario>) => (world = createWorld({ description: "", ...scenario }));

beforeEach(() => {
  vi.useFakeTimers({ now: new Date("2026-06-10T09:00:00+10:00") });
  open({});
});

test("what is chosen by hand gives way when the same entry has its turn again the next day", () => {
  open({ clock: "23:00" });
  ask("PATCH", "/api/settings", { layout: "planets", schedule: { entries: [{ from: "22:30", to: "07:00", show: "photos" }] } });
  const display = ask<DisplayStatus>("POST", "/api/display", { layout: "planets" });
  expect(display).toMatchObject({ showing: "planets", by_hand: true, until: "2026-06-11T22:30:00+10:00", then: "photos" });
});

test("a schedule made from a list that is not the display's any more is refused, and what it was made from is not kept", () => {
  const night = { from: "22:30", to: "07:00", show: "off", brightness: 60 } as const;
  const noon = { from: "12:00", to: "13:00", show: "photos", brightness: 20 } as const;
  const settings = ask<Settings>("PATCH", "/api/settings", { schedule: { was: [night], entries: [night, noon] } });
  expect(settings.schedule).toEqual({ enabled: false, entries: [night, noon] });
  expect(() => ask("PATCH", "/api/settings", { schedule: { was: [night], entries: [] } })).toThrow("changed on another phone");
});

test("a display without its memory card takes a change, and says that it keeps none", () => {
  open({ isForgetful: true });
  expect(ask<Settings>("PATCH", "/api/settings", { brightness: 20 }).brightness).toBe(20);
  expect(ask<Status>("GET", "/api/status").storage.read_only).toBe(true);
});

test("a brightness that no display has is refused, wherever it is asked for", () => {
  expect(() => ask("POST", "/api/display", { brightness: 0 })).toThrow("brightness must be a whole number");
});

test("an entry of the schedule has its own brightness, or is given the display's, and one that no display has is refused", () => {
  const morning = { from: "07:00", to: "10:00", show: "weather" } as const;
  const change = (entry: object) => ask<Settings>("PATCH", "/api/settings", { schedule: { enabled: true, entries: [entry] } });
  expect(change(morning).schedule.entries).toEqual([{ ...morning, brightness: 60 }]);
  for (const wrong of [0, 101, 20.5, "50", null]) {
    expect(() => change({ ...morning, brightness: wrong })).toThrow("a brightness from 1 to 100");
  }
  change({ ...morning, brightness: 20 });
  expect(readStatus().display.brightness).toBe(20);
  change({ ...morning, show: "off", brightness: 20 });
  expect(readStatus().display.brightness).toBe(60);
});

test("a brightness set by hand beats the entry's until there is a new schedule, and a layout chosen by hand does not", () => {
  const schedule = { enabled: true, entries: [{ from: "07:00", to: "10:00", show: "weather", brightness: 20 }] };
  ask("PATCH", "/api/settings", { schedule });
  expect(ask<DisplayStatus>("POST", "/api/display", { brightness: 45 }).brightness).toBe(45);
  ask("PATCH", "/api/settings", { schedule });
  expect(readStatus().display.brightness).toBe(20);
  expect(ask<DisplayStatus>("POST", "/api/display", { layout: "planets" }).brightness).toBe(20);
});

test("there is no picture of photos that are not there", () => {
  open({ isEmpty: true });
  expect(() => ask("GET", "/api/art/screens/photos")).toThrow("There are no photos to show.");
});

test("a card that cannot be written to keeps no change, but the panel follows all the same", () => {
  open({ isReadOnly: true });
  const patch = { brightness: 20, power: "off", music: { takes_over: false } };
  expect(() => ask("PATCH", "/api/settings", patch)).toThrow("couldn't save this to its storage");
  expect(ask<Settings>("GET", "/api/settings")).toMatchObject({ brightness: 20, power: "off", music: { takes_over: true } });
});

test("it notes when it was switched off, until it is on again", () => {
  expect(ask<Settings>("PATCH", "/api/settings", { power: "off" }).switched_off_at).toBe("2026-06-10T09:00:00+10:00");
  expect(ask<Settings>("PATCH", "/api/settings", { power: "on" }).switched_off_at).toBeNull();
});

test("a piece ends when it is stopped and when a screen is chosen", () => {
  for (const [method, path, body] of [
    ["DELETE", "/api/display/special", {}],
    ["POST", "/api/display", { layout: "weather" }],
  ] as const) {
    ask("POST", "/api/display/special", { piece: "new-year" });
    expect(ask<Status>("GET", "/api/status").display.showing).toBe("special");
    expect(ask<DisplayStatus>(method, path, body).showing).not.toBe("special");
  }
});

test("the status has the fields the app sends, and every test pattern", () => {
  const { panel, display } = ask<Status>("GET", "/api/status");
  expect(panel).toMatchObject({ hello: null, stats: null });
  expect(display.scenes).toEqual(["grey", "white", "gradient", "checker", "bars", "sweep", "scroll", "startup"]);
});

test("an update is offered with its notes, and the version that runs has its own", () => {
  open({ update: "available" });
  const { version, updater } = ask<Status>("GET", "/api/status");
  expect(updater.status?.available?.notes).toContain("On an iPhone, a birthday or an anniversary can now be set in one go.");
  const running = ask<ReleaseNotes>("GET", "/api/release-notes");
  expect(running.version).toBe(version);
  expect(running.notes).toContain("The weather page shows the coming week.");
});

test("a PIN chosen during setup counts once the Wi-Fi details have worked, and nothing is open before", () => {
  open({ setup: "needed" });
  const submit = (password: string) => {
    ask("POST", "/api/setup/wifi", { ssid: "Home", password, pin: "5678" });
    vi.advanceTimersByTime(5_000);
  };
  submit("wrong");
  expect(isLocked(world, "")).toBe(true);
  expect(world.access.pin).toBeNull();
  submit("long enough");
  expect(isLocked(world, "")).toBe(false);
  expect(world.access.pin).toBe("5678");
});

test("a reset forgets the two dates and keeps the other settings", () => {
  ask("PATCH", "/api/settings", { brightness: 35, special_days: { birthday: "2024-03-09", anniversary: "2024-03-10" } });
  ask("POST", "/api/device/reset");
  const { brightness, special_days: days } = ask<Settings>("GET", "/api/settings");
  expect(brightness).toBe(35);
  expect(days).toMatchObject({ birthday: null, anniversary: null, valentines: true });
});

test("the countdown is off and the decorations are on until somebody changes them, and what they cannot be is refused", () => {
  const { planets, special_days: days } = ask<Settings>("GET", "/api/settings");
  expect(planets.christmas_countdown).toBe("none");
  expect(days).toMatchObject({ christmas_decorations: true, birthday_decorations: true });

  const patch = { planets: { christmas_countdown: "bottom-left" }, special_days: { christmas_decorations: false } };
  expect(ask<Settings>("PATCH", "/api/settings", patch)).toMatchObject(patch);
  expect(() => ask("PATCH", "/api/settings", { planets: { christmas_countdown: "middle" } })).toThrow("_");
  expect(ask<Settings>("GET", "/api/settings")).toMatchObject(patch);
});

test("the planets are in the middle until the galaxy is chosen, and nothing else can be", () => {
  expect(ask<Settings>("GET", "/api/settings").planets.view).toBe("planets");
  const patch = { planets: { view: "galaxy" } };
  expect(ask<Settings>("PATCH", "/api/settings", patch)).toMatchObject(patch);
  expect(() => ask("PATCH", "/api/settings", { planets: { view: "nebula" } })).toThrow("planets.view");
  expect(ask<Settings>("GET", "/api/settings")).toMatchObject(patch);
});

test("every forest there is can be chosen and has a picture, and what the forest cannot be is refused", () => {
  const { backgrounds } = ask<Forests>("GET", "/api/forests");
  for (const background of backgrounds) {
    expect(ask<Settings>("PATCH", "/api/settings", { forest: { background } }).forest).toMatchObject({
      background, clock_shown: true, clock_position: "bottom", clock_size: "medium", clock_color: "cream",
    });
    expect(ask("GET", `/api/art/forests/${background}`)).toBeInstanceOf(Buffer);
  }
  expect(() => ask("GET", "/api/art/forests/desert")).toThrow("no such forest");
  for (const wrong of [{ background: "desert" }, { clock_position: "centre" }, { clock_size: "huge" }, { clock_color: "blue" }]) {
    expect(() => ask("PATCH", "/api/settings", { forest: wrong })).toThrow("forest.");
  }
  expect(ask<DisplayStatus>("POST", "/api/display", { layout: "forest" })).toMatchObject({ showing: "forest", layout: "forest" });
  expect(ask("GET", "/api/art/screens/forest")).toBeInstanceOf(Buffer);
});

const pretend = (now: unknown) => ask<DevSwitches>("PATCH", "/api/dev", { now }).now;
const readStatus = () => ask<Status>("GET", "/api/status");

test("the display pretends that it is another time, which runs on from there, until it is told the real one", () => {
  expect(ask<DevSwitches>("GET", "/api/dev").now).toBe("");
  // Summer time has begun by then
  expect(pretend("2026-12-24T23:59")).toBe("2026-12-24T23:59");
  expect(readStatus().time.now).toBe("2026-12-24T23:59:00+11:00");
  vi.advanceTimersByTime(60_000);
  expect(readStatus().time.now).toBe("2026-12-25T00:00:00+11:00");
  expect(ask<DevSwitches>("GET", "/api/dev").now).toBe("2026-12-25T00:00");
  for (const wrong of ["tomorrow", "2026-12-25", "2026-13-25T08:00", "2026-12-25T08:00:00+11:00", 5]) {
    expect(() => pretend(wrong)).toThrow("now must be a time");
  }
  expect(readStatus().time.now).toBe("2026-12-25T00:00:00+11:00");
  expect(pretend("")).toBe("");
  expect(readStatus().time.now).toBe("2026-06-10T09:01:00+10:00");
});

test("a time that is pretended stands over the scenario's own", () => {
  open({ clock: "22:45" });
  pretend("2026-12-25T08:00");
  expect(readStatus().time.now).toBe("2026-12-25T08:00:00+11:00");
  pretend("");
  expect(readStatus().time.now).toBe("2026-06-10T22:45:00+10:00");
});

test.each([
  ["2026-11-29T23:59", false],
  ["2026-11-30T00:00", true],
  ["2026-12-24T23:59", true],
  ["2026-12-25T00:00", false],
  ["2027-01-01T00:00", false],
])("whether the countdown is offered at %s: %s", (now, isOffered) => {
  pretend(now);
  expect(readStatus().display.christmas_countdown_offered).toBe(isOffered);
});

test("a display whose clock is not set offers no countdown", () => {
  pretend("2026-12-10T12:00");
  ask("PATCH", "/api/dev", { clock_synced: false });
  expect(readStatus().display.christmas_countdown_offered).toBe(false);
});

const PREVIEW = "/api/display/forecast-preview";
const readShowing = () => {
  const { showing, because } = readStatus().display;
  return [showing, because];
};

test("a coming hour or day is previewed for twenty seconds after it was last asked for, or until its end", () => {
  const { hourly, daily } = ask<Weather>("GET", "/api/weather");
  const before = readShowing();
  expect(before[1]).not.toBe("forecast");
  expect(ask("PUT", PREVIEW, { hour: hourly[2]!.time })).toEqual({});
  expect(readShowing()).toEqual(["weather", "forecast"]);
  vi.advanceTimersByTime(15_000);
  ask("PUT", PREVIEW, { day: daily[1]!.date });
  vi.advanceTimersByTime(19_999);
  expect(readShowing()).toEqual(["weather", "forecast"]);
  vi.advanceTimersByTime(1);
  expect(readShowing()).toEqual(before);

  ask("PUT", PREVIEW, { day: daily[1]!.date });
  expect(ask("DELETE", PREVIEW)).toEqual({});
  expect(readShowing()).toEqual(before);
  expect(ask("DELETE", PREVIEW)).toEqual({});
});

test("only what is ahead in the forecast can be previewed", () => {
  const { hourly, daily } = ask<Weather>("GET", "/api/weather");
  const readRefusal = (body: Record<string, unknown>) => {
    try {
      ask("PUT", PREVIEW, body);
    } catch (error) {
      return (error as Refusal).status;
    }
    return 200;
  };
  expect(readRefusal({ hour: hourly[0]!.time })).toBe(409);
  expect(readRefusal({ day: daily[0]!.date })).toBe(409);
  expect(readRefusal({ day: "2030-01-01" })).toBe(409);
  for (const malformed of [{}, { hour: 3 }, { hour: hourly[1]!.time, day: daily[1]!.date }]) {
    expect(readRefusal(malformed)).toBe(400);
  }
  expect(readShowing()[1]).not.toBe("forecast");
});

test("a preview takes the place of the music, but lights no display that is off", () => {
  open({ isMusicOn: true });
  const [, next] = ask<Weather>("GET", "/api/weather").hourly;
  ask("PUT", PREVIEW, { hour: next!.time });
  expect(readShowing()).toEqual(["weather", "forecast"]);
  ask("PATCH", "/api/settings", { power: "off" });
  expect(readShowing()).toEqual(["off", "power"]);
});

test("a display without the internet previews the forecast it still has", () => {
  open({ isOffline: true });
  const { hourly, stale } = ask<Weather>("GET", "/api/weather");
  expect(stale).toBe(true);
  ask("PUT", PREVIEW, { hour: hourly[5]!.time });
  expect(readShowing()).toEqual(["weather", "forecast"]);
});

test("a book moves between the lists, and is finished today unless its day is given", () => {
  open({ isEmpty: true });
  const book = ask<Book>("POST", "/api/books", { title: " Emma ", author: "Jane Austen", state: "reading" });
  expect(book).toMatchObject({ title: "Emma", state: "reading", finished_on: null });
  expect(ask<Book>("PATCH", `/api/books/${book.id}`, { state: "read" }).finished_on).toBe("2026-06-10");
  ask("PATCH", `/api/books/${book.id}`, { finished_on: "2025-12-31" });
  expect(ask<Books>("GET", "/api/books")).toMatchObject({ year: 2026, read: [], years: [{ year: 2025, target: null, read: 1 }] });
  expect(ask<Book>("PATCH", `/api/books/${book.id}`, { state: "planned" }).finished_on).toBeNull();
  expect(() => ask("PATCH", `/api/books/${book.id}`, { state: "read", finished_on: "2026-06-11" })).toThrow("in the future");
  ask("DELETE", `/api/books/${book.id}`);
  expect(() => ask("DELETE", `/api/books/${book.id}`)).toThrow("no longer on the display");
});

test("the target is this year's, and can be taken away", () => {
  open({ isEmpty: true });
  ask("PUT", "/api/books/target", { target: 24 });
  expect(ask<Books>("GET", "/api/books").target).toBe(24);
  ask("PUT", "/api/books/target", { target: null });
  expect(ask<Books>("GET", "/api/books").target).toBeNull();
  for (const target of [0, 501, 2.5, "24"]) {
    expect(() => ask("PUT", "/api/books/target", { target })).toThrow("from 1 to 500");
  }
  ask("PATCH", "/api/dev", { clock_synced: false });
  expect(() => ask("PUT", "/api/books/target", { target: 24 })).toThrow("clock isn't set");
});

test("what counts books is no ordinary corner, and nothing else can stand in place of one", () => {
  const change = (planets: object) => ask<Settings>("PATCH", "/api/settings", { planets }).planets;
  const book_corners = ["none", "books-read", "none", "none"];
  expect(change({ book_corners }).book_corners).toEqual(book_corners);
  expect(() => change({ book_corners: ["date", "none", "none", "none"] })).toThrow("planets.book_corners");
  expect(() => change({ corners: ["books-read", "none", "none", "none"] })).toThrow("planets.corners");
});
