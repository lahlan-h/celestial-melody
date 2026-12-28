import { act } from "react";
import { expect, test, vi } from "vitest";

import { fakeDisplay, render } from "./test/setup";
import { clearResources } from "./api/useResource";
import { GateContext } from "./gateActions";
import Shell from "./Shell";
import { ThemeProvider } from "./theme/useTheme";

const SETTINGS = {
  brightness: 60,
  layout: "planets",
  power: "off",
  planets: { view: "planets" },
  weather: { place: null },
  clock: { twenty_four_hour: false },
  schedule: { enabled: false, entries: [] },
};
const STATUS = {
  version: "0.4.0",
  display: { showing: "off", because: "power", until: null, layout: "planets", between: "", photo: null, piece: "", brightness: 60 },
  time: { now: "2024-03-09T20:15:00+11:00", synced: true },
  storage: { read_only: false },
  thermal: { stage: "normal" },
  device: { under_voltage: { value: false } },
  network: { online: true, internet: true },
  panel: { connected: true },
  updater: { status: null },
};

test("a dashboard left open follows a display that is switched on elsewhere", async () => {
  clearResources();
  vi.useFakeTimers();
  // A live picture on which no frame ever arrives
  vi.stubGlobal("EventSource", class extends EventTarget {
    close() {}
  });
  let settings = SETTINGS;
  let status = STATUS;
  fakeDisplay(({ path }) => ({ body: path === "/api/status" ? status : path === "/api/settings" ? settings : [] }));
  const gate = { session: {} as never, checkSession: () => {}, expectRestart: () => {}, deviceWasReset: () => {} };
  await render(
    <ThemeProvider>
      <GateContext value={gate}>
        <Shell onVersion={() => {}} />
      </GateContext>
    </ThemeProvider>,
  );
  const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
  await pass(100);
  const readSentence = () => document.querySelector("h1")!.textContent;
  expect(readSentence()).toBe("The display is off.");

  settings = { ...SETTINGS, power: "on" };
  status = { ...STATUS, display: { ...STATUS.display, showing: "planets", because: "chosen" } };
  await pass(10_000);
  expect(readSentence()).toBe("Showing the planets.");
});
