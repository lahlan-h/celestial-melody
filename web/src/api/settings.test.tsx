import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { fakeDisplay, render, settle } from "../test/setup";
import { useSettings, useSettingsPoll } from "./settings";
import { StatusProvider } from "./status";
import type { Settings, SettingsPatch } from "./types";
import { applyPatch } from "./settings";
import { clearResources } from "./useResource";

const SETTINGS = {
  brightness: 60,
  layout: "photos",
  photos: { overlay: "none", interval_seconds: 30 },
  weather: { place: { name: "Melbourne", region: "Victoria" }, units: "celsius" },
  schedule: { enabled: true, entries: [{ from: "22:30", to: "07:00", show: "off", brightness: 60 }] },
} as unknown as Settings;

let settings: ReturnType<typeof useSettings>;

const Reader = () => {
  settings = useSettings();
  return null;
};

beforeEach(() => clearResources());

test("a patch merges groups and replaces lists and the place whole", () => {
  const patched = applyPatch(SETTINGS, {
    photos: { overlay: "clock" },
    weather: { place: null },
    schedule: { entries: [] },
  });
  expect(patched.photos).toEqual({ overlay: "clock", interval_seconds: 30 });
  expect(patched.weather).toEqual({ place: null, units: "celsius" });
  expect(patched.schedule).toEqual({ enabled: true, entries: [] });
  expect(patched.brightness).toBe(60);
});

test("a refused change goes back without taking a later one with it", async () => {
  let kept = SETTINGS;
  fakeDisplay(({ path, method, body }) => {
    if (path === "/api/status") return { body: {} };
    if (method === "GET") return { body: kept };
    const patch = body as SettingsPatch;
    if (patch.brightness !== undefined) return { status: 507, body: { error: "The card is full." } };
    kept = applyPatch(kept, patch);
    return { body: kept };
  });
  await render(
    <StatusProvider>
      <Reader />
    </StatusProvider>,
  );
  await settle();

  let answers: Promise<boolean[]>;
  await act(async () => {
    answers = Promise.all([settings.change({ brightness: 90 }), settings.change({ layout: "now-playing" })]);
  });
  expect(await answers!).toEqual([false, true]);
  await settle();
  expect(settings.data).toMatchObject({ brightness: 60, layout: "now-playing" });
});

test("the settings follow what another phone and the display itself change", async () => {
  vi.useFakeTimers();
  let kept = SETTINGS;
  fakeDisplay(({ path }) => ({ body: path === "/api/status" ? {} : kept }));
  const Page = () => {
    useSettingsPoll();
    return <Reader />;
  };
  await render(
    <StatusProvider>
      <Page />
    </StatusProvider>,
  );
  await act(() => vi.advanceTimersByTimeAsync(0));
  expect(settings.data!.brightness).toBe(60);
  kept = { ...SETTINGS, brightness: 25 };
  await act(() => vi.advanceTimersByTimeAsync(5_000));
  expect(settings.data!.brightness).toBe(25);
});

test("a change that shows although it cannot be kept is read back after the refusal", async () => {
  let shown = SETTINGS;
  fakeDisplay(({ path, method, body }) => {
    if (path === "/api/status") return { body: {} };
    if (method === "GET") return { body: shown };
    shown = applyPatch(shown, body as SettingsPatch);
    return { status: 507, body: { error: "The display couldn't save this to its storage." } };
  });
  await render(
    <StatusProvider>
      <Reader />
    </StatusProvider>,
  );
  await settle();
  await act(async () => void (await settings.change({ brightness: 25 })));
  expect(settings.data!.brightness).toBe(25);
});
