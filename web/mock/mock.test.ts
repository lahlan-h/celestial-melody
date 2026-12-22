import { beforeEach, expect, test, vi } from "vitest";

import type { DisplayStatus, Settings, Status } from "../src/api/types.ts";
import { accessRoutes, isLocked } from "./access.ts";
import { artRoutes } from "./frames.ts";
import { matchPath, type MockRequest } from "./http.ts";
import type { Scenario } from "./scenarios.ts";
import { settingsRoutes } from "./settings.ts";
import { statusRoutes } from "./status.ts";
import { createWorld, type World } from "./world.ts";

// The mock is only of use while it answers as the app does. These are the answers it once had wrong.

let world: World;

/** Asks the simulated display. A refusal is thrown. */
const ask = <T>(method: string, path: string, body: Record<string, unknown> = {}): T => {
  for (const route of [...accessRoutes, ...statusRoutes, ...settingsRoutes, ...artRoutes]) {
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
  const night = { from: "22:30", to: "07:00", show: "off" } as const;
  const noon = { from: "12:00", to: "13:00", show: "photos" } as const;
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

test("there is no picture of photos that are not there", () => {
  open({ isEmpty: true });
  expect(() => ask("GET", "/api/art/screens/photos")).toThrow("There are no photos to show.");
});

test("a card that cannot be written to keeps no change, but the display is switched on all the same", () => {
  open({ isReadOnly: true });
  expect(() => ask("PATCH", "/api/settings", { brightness: 20 })).toThrow("couldn't save this to its storage");
  expect(ask<Settings>("GET", "/api/settings").brightness).toBe(60);

  world.settings.settings.power = "off";
  expect(() => ask("PATCH", "/api/settings", { power: "on" })).toThrow("couldn't save this to its storage");
  expect(ask<Settings>("GET", "/api/settings").power).toBe("on");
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
