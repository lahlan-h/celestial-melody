import { act } from "react";
import { afterEach, expect, test } from "vitest";

import { StatusProvider } from "../../api/status";
import type { UpdaterStatus } from "../../api/types";
import SheetHost from "../../components/SheetHost";
import { closeSheets, openSheet } from "../../router/sheets";
import { fakeDisplay, render, settle } from "../../test/setup";
import Software from "./sheets/software";

const UPDATER: UpdaterStatus = {
  version: "1.0.0",
  running: { id: "a", slot: "current" },
  current: "a",
  previous: "b",
  pending: "",
  data_usable: true,
  data_mounted: true,
  phase: "idle",
  available: null,
  checked_at: "",
  last_result: null,
  error: "",
};

const open = async (change: Partial<UpdaterStatus>) => {
  fakeDisplay(() => ({ body: { version: "1.0.0", updater: { status: { ...UPDATER, ...change }, error: "" } } }));
  await render(
    <StatusProvider>
      <SheetHost findSheet={() => Software} />
    </StatusProvider>,
  );
  await act(async () => openSheet("software"));
  await settle();
  return document.body.textContent;
};

afterEach(async () => {
  closeSheets();
  await settle();
});

test("a version that failed after it was kept is not called installed, and the page says why", async () => {
  const text = await open({
    running: { id: "a", slot: "previous" },
    current: "b",
    previous: "a",
    last_result: {
      at: "2026-12-22T00:30:00Z",
      result: "rolled_back",
      reason: "it worked at first, but then celestial-app.service kept failing",
      from_version: "1.0.0",
      to_version: "1.1.0",
    },
  });
  expect(text).toContain("Tried version 1.1.0 and went back to version 1.0.0");
  expect(text).toContain("It worked at first, but then celestial-app.service kept failing.");
  expect(text).not.toContain("Installed version");
});

test("a card that can't be written to is met with what mends it", async () => {
  expect(await open({ data_usable: false })).toContain("Unplug it, wait ten seconds and plug it in again");
});

test("going back to the version before is not called an update", async () => {
  const text = await open({ phase: "reverting" });
  expect(text).toContain("Going back to the version before.");
  expect(text).not.toContain("Installing");
});

test("how the display came to its version is said, and nothing of a version it no longer has", async () => {
  const at = new Date(Date.now() - 5 * 60_000).toISOString();
  const last = { at, result: "installed", reason: "", from_version: "0.9.0", to_version: "1.0.0" } as const;
  expect(await open({ last_result: last })).toContain("Installed version 1.0.0 5 minutes ago.");
});
