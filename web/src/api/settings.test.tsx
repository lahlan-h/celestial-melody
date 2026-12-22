import { act } from "react";
import { beforeEach, expect, test } from "vitest";

import { fakeDisplay, render, settle } from "../test/setup";
import { useSettings } from "./settings";
import { StatusProvider } from "./status";
import type { Settings, SettingsPatch } from "./types";
import { applyPatch } from "./settings";
import { clearResources } from "./useResource";

const SETTINGS = {
  brightness: 60,
  layout: "photos",
  photos: { overlay: "none", interval_seconds: 30 },
  weather: { place: { name: "Melbourne", region: "Victoria" }, units: "celsius" },
  schedule: { enabled: true, entries: [{ from: "22:30", to: "07:00", show: "off" }] },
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
