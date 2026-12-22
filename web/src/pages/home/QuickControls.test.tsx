import { beforeEach, expect, test } from "vitest";

import { applyPatch, useSettings } from "../../api/settings";
import { StatusProvider, useStatus } from "../../api/status";
import type { Settings, SettingsPatch } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { click, fakeDisplay, render, settle } from "../../test/setup";
import QuickControls from "./QuickControls";

const SETTINGS = {
  brightness: 60,
  layout: "photos",
  power: "on",
  schedule: { enabled: true, entries: [{ from: "22:30", to: "07:00", show: "off" }] },
} as unknown as Settings;

const Controls = () => <QuickControls settings={useSettings()} status={useStatus().data} />;

const open = async (display: { showing: string; because: string }) => {
  let kept = SETTINGS;
  const requests = fakeDisplay(({ method, path, body }) => {
    if (path === "/api/status") return { body: { display, thermal: { stage: "normal" } } };
    if (method === "PATCH") kept = applyPatch(kept, body as SettingsPatch);
    return { body: kept };
  });
  await render(
    <StatusProvider>
      <Controls />
    </StatusProvider>,
  );
  await settle();
  return () => requests.filter(({ method }) => method === "PATCH").map(({ body }) => body);
};

const powerSwitch = () => document.querySelector('[role="switch"][aria-label="Display on"]')!;

beforeEach(clearResources);

test("the switch turns the display off, and says when it comes back by itself", async () => {
  const sent = await open({ showing: "photos", because: "chosen" });
  expect(powerSwitch().getAttribute("aria-checked")).toBe("true");
  await click("Display on");
  await settle();
  expect(sent()).toEqual([{ power: "off" }]);
  expect(powerSwitch().getAttribute("aria-checked")).toBe("false");
  expect(document.body.textContent).toContain("It comes back on by itself at the schedule's next change.");
});

test("a display that the schedule has off is shown as off, and can be switched on", async () => {
  const sent = await open({ showing: "off", because: "schedule" });
  expect(powerSwitch().getAttribute("aria-checked")).toBe("false");
  await click("Display on");
  await settle();
  expect(sent()).toEqual([{ power: "on" }]);
  expect(powerSwitch().getAttribute("aria-checked")).toBe("true");
});

test("a display that is switched on without being able to keep it is shown as on", async () => {
  let kept = { ...SETTINGS, power: "off" } as Settings;
  fakeDisplay(({ method, path }) => {
    if (path === "/api/status") return { body: { display: { showing: "off", because: "power" }, thermal: { stage: "normal" } } };
    if (method !== "PATCH") return { body: kept };
    kept = { ...kept, power: "on" };
    return { status: 507, body: { error: "The display couldn't save this to its storage." } };
  });
  await render(
    <StatusProvider>
      <Controls />
    </StatusProvider>,
  );
  await settle();
  expect(powerSwitch().getAttribute("aria-checked")).toBe("false");
  await click("Display on");
  await settle();
  await settle();
  expect(powerSwitch().getAttribute("aria-checked")).toBe("true");
});
