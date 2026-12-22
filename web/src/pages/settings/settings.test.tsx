import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { applyPatch } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { Session, Settings as AllSettings, SettingsPatch } from "../../api/types";
import { clearResources } from "../../api/useResource";
import Toasts from "../../components/Toasts";
import { GateContext, type GateActions } from "../../gateActions";
import { click, fakeDisplay, render, settle, submit, type } from "../../test/setup";
import { ThemeProvider } from "../../theme/useTheme";
import Settings from ".";

const SETTINGS: AllSettings = {
  brightness: 60,
  layout: "photos",
  photos: { overlay: "none", interval_seconds: 30, order: "ordered", transition: "crossfade", info_every: 5 },
  clock: { twenty_four_hour: true, quote: true },
  weather: { place: null, units: "celsius" },
  music: { takes_over: true },
  schedule: { enabled: true, entries: [{ from: "22:30", to: "07:00", show: "off" }] },
  test_pattern: "",
};
const HOBART = { name: "Hobart", region: "Tasmania", country: "Australia", latitude: -42.9, longitude: 147.3, timezone: "Australia/Hobart" };
const FULL = "The display's memory card is full.";

let gate: GateActions;
let isFull: boolean;
let kept: AllSettings;
/** Other answers, by method and path. */
let answers: Record<string, { status?: number; body?: unknown }>;

const open = async (section: string, query = "") => {
  const requests = fakeDisplay(({ method, path, body }) => {
    const answer = answers[`${method} ${path}`];
    if (answer) return answer;
    if (path === "/api/settings") {
      if (method === "PATCH" && isFull) return { status: 507, body: { error: FULL } };
      if (method === "PATCH") kept = applyPatch(kept, body as SettingsPatch);
      return { body: kept };
    }
    return { status: 500, body: { error: "not in this test" } };
  });
  await render(
    <ThemeProvider>
      <GateContext value={gate}>
        <StatusProvider>
          <Settings detail={section} query={new URLSearchParams(query)} />
          <Toasts />
        </StatusProvider>
      </GateContext>
    </ThemeProvider>,
  );
  await settle();
  return requests;
};

const pageText = () => document.body.textContent;

beforeEach(() => {
  clearResources();
  vi.stubGlobal("matchMedia", () => ({ matches: false, addEventListener() {}, removeEventListener() {} }));
  // jsdom has the dialog element without its methods
  HTMLDialogElement.prototype.showModal = function () { this.open = true; };
  HTMLDialogElement.prototype.close = function () { this.open = false; };
  isFull = false;
  kept = SETTINGS;
  answers = {};
  gate = {
    session: { version: "0.4.0", dev: false, setup: "done", locked: false, pin_set: true } satisfies Session,
    checkSession: vi.fn(),
    expectRestart: vi.fn(),
    deviceWasReset: vi.fn(),
  };
});

test("a refused change goes back to what it was and says why", async () => {
  isFull = true;
  await open("display");
  await click("Quote of the day");
  await settle();
  expect(document.querySelector('[aria-label="Quote of the day"][role="switch"]')!.getAttribute("aria-checked")).toBe("true");
  expect(pageText()).toContain(FULL);
});

test("a schedule entry that is refused stays open with what was typed, and is saved once it can be", async () => {
  isFull = true;
  await open("schedule");
  await click("Add a time");
  const from = document.querySelector<HTMLInputElement>('input[type="time"]')!;
  expect(from.value).toBe("22:30");
  await type("From", "18:15");
  await submit();
  await settle();
  expect(document.querySelector("dialog")!.textContent).toContain(FULL);
  expect(document.querySelector<HTMLInputElement>('input[type="time"]')!.value).toBe("18:15");
  expect(kept.schedule.entries).toHaveLength(1);

  isFull = false;
  await submit();
  await settle();
  expect(document.querySelector("dialog")).toBeNull();
  expect(kept.schedule.entries).toEqual([
    { from: "22:30", to: "07:00", show: "off" },
    { from: "18:15", to: "07:00", show: "off" },
  ]);
  expect(pageText()).toContain("Not used from 22:30 to 07:00");
});

test("removing an entry leaves the others", async () => {
  kept = { ...SETTINGS, schedule: { enabled: true, entries: [...SETTINGS.schedule.entries, { from: "09:00", to: "10:00", show: "photos" }] } };
  await open("schedule");
  await act(async () => document.querySelectorAll<HTMLElement>("section button")[1]!.click());
  await click("Remove this time");
  await settle();
  expect(kept.schedule.entries).toEqual([{ from: "09:00", to: "10:00", show: "photos" }]);
});

test("a place that could not be saved leaves the search as it was typed", async () => {
  answers["GET /api/weather/places?q=hob"] = { body: [HOBART] };
  isFull = true;
  await open("weather");
  await type("Search", "hob");
  await submit();
  await settle();
  const choose = () =>
    act(async () => [...document.querySelectorAll("button")].find((each) => each.textContent!.startsWith("Hobart"))!.click());
  await choose();
  await settle();
  expect(document.querySelector<HTMLInputElement>('input[type="search"]')!.value).toBe("hob");
  expect(pageText()).toContain(FULL);

  isFull = false;
  await choose();
  await settle();
  expect(kept.weather.place).toEqual(HOBART);
  expect(document.querySelector<HTMLInputElement>('input[type="search"]')!.value).toBe("");
});

test("a login that came back without a link says so and offers another", async () => {
  answers["GET /api/spotify"] = { body: { configured: true, linked: false, account: "", error: "", playing: null } };
  await open("spotify", "linked=0");
  expect(pageText()).toContain("Spotify wasn't linked. Try again.");
  expect(pageText()).toContain("You'll sign in on Spotify's site, then come straight back here.");
});

test("without Spotify's app details there is nothing to tap", async () => {
  answers["GET /api/spotify"] = { body: { configured: false, linked: false, account: "", error: "", playing: null } };
  await open("spotify");
  expect(pageText()).toContain("Spotify isn't set up on this display");
  expect([...document.querySelectorAll("button")].map((each) => each.textContent)).not.toContain("Link Spotify");
});

test("a wrong current PIN is said, and the new one is kept", async () => {
  answers["PUT /api/pin"] = { status: 401, body: { error: "That PIN isn't right. Try again." } };
  await open("security");
  await type("Current", "1111");
  await type("New", "5678");
  await type("Repeat", "5678");
  await submit();
  await settle();
  expect(pageText()).toContain("That PIN isn't right. Try again.");
  expect(document.querySelector<HTMLInputElement>('input[aria-label="New"]')!.value).toBe("5678");
  expect(gate.checkSession).not.toHaveBeenCalled();

  answers["PUT /api/pin"] = { body: {} };
  await type("Current", "1234");
  await submit();
  await settle();
  expect(gate.checkSession).toHaveBeenCalledOnce();
});

test("a first PIN is sent without a current one, and only when it was typed twice alike", async () => {
  gate.session = { ...gate.session, pin_set: false };
  answers["PUT /api/pin"] = { body: {} };
  const requests = await open("security");
  const sent = () => requests.filter(({ method }) => method === "PUT").map(({ body }) => body);
  expect(document.querySelector('input[aria-label="Current"]')).toBeNull();
  await type("New", "5678");
  await type("Repeat", "5679");
  await submit();
  expect(sent()).toEqual([]);
  expect(pageText()).toContain("The two new PINs are different.");
  await type("Repeat", "5678");
  await submit();
  await settle();
  expect(sent()).toEqual([{ new: "5678" }]);
});

test("a reset is asked about first, and the gates are told once it was accepted", async () => {
  answers["POST /api/device/reset"] = { status: 202, body: {} };
  await open("device");
  await click("Reset device");
  expect(gate.deviceWasReset).not.toHaveBeenCalled();
  await click("Reset");
  await settle();
  expect(gate.deviceWasReset).toHaveBeenCalledOnce();
});

test("the preview's switches exist only in the preview", async () => {
  answers["GET /api/spotify"] = { body: { configured: true, linked: false, account: "", error: "", playing: null } };
  await open("preview");
  expect(document.querySelector("h1")!.textContent).toBe("Settings");
  expect(pageText()).not.toContain("Preview");
});
