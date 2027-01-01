import { act } from "react";
import { afterEach, beforeEach, expect, test } from "vitest";

import { applyPatch } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { Settings, SettingsPatch } from "../../api/types";
import { clearResources } from "../../api/useResource";
import SheetHost from "../../components/SheetHost";
import { closeSheets, openSheet } from "../../router/sheets";
import { click, fakeDisplay, render, settle } from "../../test/setup";
import GardenSheet from "./sheets/garden";

beforeEach(() => clearResources());

afterEach(async () => {
  closeSheets();
  // The browser's history takes a moment
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 20))));
});

test("the time and the number of books are written over the garden, each until it is switched off", async () => {
  let settings = { garden: { clock_shown: true, count_shown: true } } as Settings;
  const requests = fakeDisplay(({ method, path, body }) => {
    if (path === "/api/status") return { body: { time: { now: "2026-12-10T12:00:00+11:00" } } };
    if (method === "PATCH") settings = applyPatch(settings, body as SettingsPatch);
    return { body: settings };
  });
  await render(
    <StatusProvider>
      <SheetHost findSheet={() => GardenSheet} />
    </StatusProvider>,
  );
  await act(async () => openSheet("garden"));
  await settle();
  await click("Show the time");
  await settle();
  await click("Show the number of books");
  await settle();
  expect(requests.filter(({ method }) => method === "PATCH").map(({ body }) => body)).toEqual([
    { garden: { clock_shown: false } },
    { garden: { count_shown: false } },
  ]);
  const switches = [...document.querySelectorAll('[role="switch"]')].map((each) => each.getAttribute("aria-checked"));
  expect(switches).toEqual(["false", "false"]);
});
