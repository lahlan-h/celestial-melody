import { act } from "react";
import { expect, test, vi } from "vitest";

import { applyPatch, useSettings } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { Settings, SettingsPatch, Status } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { fakeDisplay, render, settle } from "../../test/setup";
import { usePictureVersion } from "./usePictureVersion";

test("the pictures are drawn anew once for a change that shows in them, and only after the display has made it", async () => {
  clearResources();
  let kept = { brightness: 60, clock: { twenty_four_hour: false } } as unknown as Settings;
  fakeDisplay(({ path, method, body }) => {
    if (path === "/api/status") return { body: {} };
    if (method === "PATCH") kept = applyPatch(kept, body as SettingsPatch);
    return { body: kept };
  });
  let moment = 0;
  vi.spyOn(Date, "now").mockImplementation(() => ++moment);

  let change: ReturnType<typeof useSettings>["change"];
  // Each version, with what the display had been told by the time a picture was asked for with it
  const asked = new Map<number, boolean>();
  const Pictures = ({ minute }: { minute: string }) => {
    const settings = useSettings();
    ({ change } = settings);
    const version = usePictureVersion(settings.answered, { now: `2024-03-09T${minute}:30+11:00` } as Status["time"]);
    if (!asked.has(version)) asked.set(version, kept.clock.twenty_four_hour);
    return null;
  };
  await render(
    <StatusProvider>
      <Pictures minute="10:00" />
    </StatusProvider>,
  );
  await settle();
  asked.clear();

  await act(async () => void (await change({ brightness: 90 })));
  await settle();
  // The version that was there all along
  expect(asked.size).toBe(1);

  asked.clear();
  await act(async () => void (await change({ clock: { twenty_four_hour: true } })));
  await settle();
  expect([...asked.values()]).toEqual([false, true]);
  vi.restoreAllMocks();
});
