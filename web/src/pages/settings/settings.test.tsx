import { act } from "react";
import type { ComponentType } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { applyPatch } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { Place, Session, Settings as AllSettings, SettingsPatch, Status } from "../../api/types";
import { clearResources } from "../../api/useResource";
import Messages from "../../components/Messages";
import SheetHost from "../../components/SheetHost";
import { GateContext, type GateActions } from "../../gateActions";
import { closeSheets, openSheet } from "../../router/sheets";
import type { SheetProps } from "../../sheets";
import { click, fakeDisplay, render, submit, type } from "../../test/setup";
import { ThemeProvider } from "../../theme/useTheme";
import Settings from ".";

const SHEETS = import.meta.glob<{ default: ComponentType<SheetProps> }>("./sheets/*.tsx", { eager: true });

const SETTINGS: AllSettings = {
  brightness: 60,
  layout: "photos",
  power: "on",
  switched_off_at: null,
  planets: { view: "planets", orbits: true, trails: false, corners: ["date", "temperature", "weather", "moon"], book_corners: ["none", "none", "none", "none"], christmas_countdown: "none" },
  forest: {
    background: "moonlit-hollow",
    clock_shown: true,
    clock_position: "bottom",
    clock_size: "medium",
    clock_color: "cream",
    clock_seconds: false,
    clock_date: false,
  },
  garden: { clock_shown: true, count_shown: true },
  photos: { overlay: "none", interval_seconds: 30, order: "ordered", transition: "crossfade", info_every: 5 },
  clock: { twenty_four_hour: true },
  weather: { place: null, units: "celsius" },
  music: { takes_over: true },
  schedule: { enabled: true, entries: [{ from: "22:30", to: "07:00", show: "off", brightness: 60 }] },
  special_days: {
    birthday: null, anniversary: null, valentines: true, new_year: true, christmas_decorations: true, birthday_decorations: true,
  },
  test_pattern: "",
};
const FULL = "The display's memory card is full.";
const STATUS = {
  version: "0.4.0",
  time: { now: "2026-12-22T15:20:00+11:00", zone: "Australia/Hobart", synced: true },
  network: { online: true, internet: true, address: "192.168.1.20", wifi: { ssid: "The Observatory", signal_dbm: -58 } },
  storage: { read_only: false, total_bytes: 32e9, free_bytes: 25e9, photo_count: 12 },
  display: { showing: "photos", because: "chosen", brightness: 45, scene: "", scenes: ["grey", "bars"] },
  thermal: { stage: "normal", panel_off: false },
  device: {
    temperature_celsius: { value: 48.4 },
    uptime_seconds: { value: 90_000 },
    memory: { value: { total_bytes: 400 * 1024 ** 2, available_bytes: 250 * 1024 ** 2 } },
    under_voltage: { value: false },
  },
  panel: { connected: true, simulated: false },
  updater: { status: null, error: "" },
} as unknown as Status;

let gate: GateActions;
let isFull: boolean;
let kept: AllSettings;
/** Other answers, by method and path. */
let answers: Record<string, { status?: number; body?: unknown }>;

/** Lets every answer and every step of the browser's history arrive. */
const settle = () => act(async () => void (await new Promise((resolve) => setTimeout(resolve, 20))));

const openPage = async (detail: string | null = null, query = "") => {
  const requests = fakeDisplay(({ method, path, body }) => {
    const answer = answers[`${method} ${path}`];
    if (answer) return answer;
    if (path === "/api/status") return { body: STATUS };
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
          <Settings detail={detail} mode={null} query={new URLSearchParams(query)} />
          <SheetHost findSheet={(name) => SHEETS[`./sheets/${name}.tsx`]?.default} />
          <Messages />
        </StatusProvider>
      </GateContext>
    </ThemeProvider>,
  );
  await settle();
  return requests;
};

const open = async (sheet: string) => {
  const requests = await openPage();
  await act(async () => openSheet(sheet));
  await settle();
  return requests;
};

const sheetTitle = () => {
  const dialog = document.querySelector<HTMLElement>("[role=dialog]")!;
  if (dialog.dataset.open !== "true") return null;
  return document.getElementById(dialog.getAttribute("aria-labelledby")!)!.textContent;
};
const refusal = () => [...document.querySelectorAll('[role="alert"]')].map((each) => each.textContent).join("");

const pageText = () => document.body.textContent;

beforeEach(() => {
  clearResources();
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

afterEach(async () => {
  closeSheets();
  await settle();
});

test("a memory card that keeps nothing leads to what mends it", async () => {
  answers["GET /api/status"] = { body: { ...STATUS, storage: { ...STATUS.storage, read_only: true } } };
  await openPage();
  expect(pageText()).toContain("The display can't use its memory card.");
  await act(async () => document.querySelector<HTMLElement>("[data-word]")!.click());
  await settle();
  expect(sheetTitle()).toBe("The memory card");
  expect(document.querySelector<HTMLAnchorElement>('a[target="_blank"]')!.href).toBe("http://celestial.local:8081/");
});

test("a refused change goes back to what it was and says why", async () => {
  isFull = true;
  await open("special-days");
  await click("Valentine's Day");
  await settle();
  expect(document.querySelector('[aria-label="Valentine\'s Day"][role="switch"]')!.getAttribute("aria-checked")).toBe("true");
  expect(pageText()).toContain(FULL);
});

test("a schedule entry that is refused stays open with what was typed, and is saved once it can be", async () => {
  isFull = true;
  await open("schedule");
  await click("Add a time");
  await settle();
  const from = () => document.querySelector<HTMLInputElement>('input[type="time"]')!;
  // The night is taken, so a new time is the morning
  expect(from().value).toBe("07:00");
  await type("From", "06:15");
  await submit();
  await settle();
  expect([sheetTitle(), refusal(), from().value]).toEqual(["Add a time", FULL, "06:15"]);
  expect(kept.schedule.entries).toHaveLength(1);

  isFull = false;
  await submit();
  await settle();
  expect(sheetTitle()).toBe("Schedule");
  expect(kept.schedule.entries).toEqual([
    { from: "22:30", to: "07:00", show: "off", brightness: 60 },
    { from: "06:15", to: "09:00", show: "weather", brightness: 45 },
  ]);
  expect(pageText()).toContain("Not used from 06:15 to 07:00");
});

test("a change to a schedule that another phone has changed meanwhile gives way to the schedule as it is now", async () => {
  const said = "The schedule was just changed on another phone. Here it is as it is now.";
  const requests = await open("schedule");
  await click("Add a time");
  await settle();
  kept = { ...SETTINGS, schedule: { enabled: true, entries: [{ from: "12:00", to: "13:00", show: "photos", brightness: 60 }] } };
  answers["PATCH /api/settings"] = { status: 409, body: { error: said } };
  await submit();
  await settle();
  expect(requests.find(({ method }) => method === "PATCH")!.body).toEqual({
    schedule: { was: SETTINGS.schedule.entries, entries: [...SETTINGS.schedule.entries, { from: "07:00", to: "09:00", show: "weather", brightness: 45 }] },
  });
  expect(sheetTitle()).toBe("Schedule");
  expect(pageText()).toContain(said);
  expect(pageText()).toContain("12:00 to 13:00");
  expect(pageText()).not.toContain("22:30");
});

test("a time that ends when it starts is not sent", async () => {
  const requests = await open("schedule-entry");
  await type("From", "09:00");
  await submit();
  await settle();
  expect(refusal()).toBe("It has to end at a different time than it starts.");
  expect(requests.filter(({ method }) => method === "PATCH")).toEqual([]);
});

test("the first time offered is the night", async () => {
  kept = { ...SETTINGS, schedule: { enabled: true, entries: [] } };
  await open("schedule-entry");
  expect(document.querySelector<HTMLInputElement>('input[type="time"]')!.value).toBe("22:30");
});

const findMoon = () => document.querySelector<HTMLInputElement>('[role="dialog"] input[type="range"]');

test("a time has its own brightness, which starts at the display's and is told in the list", async () => {
  await open("schedule");
  await click("Add a time");
  await settle();
  expect(findMoon()!.value).toBe("45");
  await type("Brightness", "20");
  await act(async () => void findMoon()!.dispatchEvent(new KeyboardEvent("keyup", { key: "ArrowLeft", bubbles: true })));
  await submit();
  await settle();
  expect(kept.schedule.entries[1]).toEqual({ from: "07:00", to: "09:00", show: "weather", brightness: 20 });
  expect(kept.brightness).toBe(60);
  expect(pageText()).toContain("Weather at 20% brightness");
  expect(pageText()).not.toContain("Off at");
});

test("the band of the day tells what a time shows and how bright", async () => {
  const evening = { from: "17:00", to: "22:30", show: "photos", brightness: 30 } as const;
  kept = { ...SETTINGS, schedule: { enabled: true, entries: [...SETTINGS.schedule.entries, evening] } };
  await open("schedule");
  const stretches = [...document.querySelectorAll('[aria-hidden="true"] > div > span')].map(({ textContent }) => textContent);
  expect(stretches).toContain("Photos30%");
  expect(stretches).toContain("Off");
});

test("a time at which the display is off has no brightness to choose", async () => {
  await open("schedule-entry");
  expect(findMoon()).not.toBeNull();
  const shows = document.querySelector<HTMLSelectElement>('[role="dialog"] select')!;
  await act(async () => {
    shows.selectedIndex = 0;
    shows.dispatchEvent(new Event("change", { bubbles: true }));
  });
  expect(findMoon()).toBeNull();
});

test("removing an entry leaves the others", async () => {
  kept = { ...SETTINGS, schedule: { enabled: true, entries: [...SETTINGS.schedule.entries, { from: "09:00", to: "10:00", show: "photos", brightness: 60 }] } };
  await open("schedule");
  await act(async () => [...document.querySelectorAll("button")].find((each) => each.textContent!.startsWith("22:30"))!.click());
  await settle();
  expect(sheetTitle()).toBe("Change this time");
  await click("Remove");
  await settle();
  expect(sheetTitle()).toBe("Schedule");
  expect(kept.schedule.entries).toEqual([{ from: "09:00", to: "10:00", show: "photos", brightness: 60 }]);
});

test("a date is kept when its box is left, and taken away when it is emptied", async () => {
  const requests = await open("special-days");
  const sent = () => requests.filter(({ method }) => method === "PATCH").map(({ body }) => body);
  const leave = async () => {
    await act(async () =>
      document.querySelector('input[type="date"]')!.dispatchEvent(new FocusEvent("focusout", { bubbles: true })),
    );
    await settle();
  };

  await type("Birthday", "2001-02-28");
  expect(sent()).toEqual([]);
  await leave();
  expect(kept.special_days).toEqual({ ...SETTINGS.special_days, birthday: "2001-02-28" });

  await leave();
  expect(sent()).toHaveLength(1);
  await type("Birthday", "");
  await leave();
  expect(kept.special_days.birthday).toBeNull();
});

test("a date that has yet to come is not sent, and stays with the reason beside it", async () => {
  const requests = await open("special-days");
  await type("Birthday", "2999-01-31");
  await submit();
  await settle();
  expect(document.querySelector<HTMLInputElement>('input[type="date"]')!.value).toBe("2999-01-31");
  expect(pageText()).toContain("The birthday can't be in the future.");
  expect(requests.filter(({ method }) => method === "PATCH")).toEqual([]);
});

test("a day that will have no surprise says why, and says so no longer once it will", async () => {
  const NO_CROSS = "The Southern Cross is not in the sky there at midnight on that date.";
  answers["GET /api/special-days"] = { body: { refusals: { anniversary: NO_CROSS } } };
  kept = { ...SETTINGS, weather: { ...SETTINGS.weather, place: { name: "Cairns" } as Place } };
  await open("special-days");
  expect(pageText()).toContain(`This won't play in Cairns. ${NO_CROSS}`);
  answers["GET /api/special-days"] = { body: { refusals: {} } };
  await click("Valentine's Day");
  await settle();
  expect(pageText()).not.toContain(NO_CROSS);
});

test("the New Year's surprise is said not to play on a display that is off by then", async () => {
  const words = "The schedule has the display off by then, so this won't play.";
  await open("special-days");
  expect(pageText()).toContain(words);
  await click("New Year");
  await settle();
  expect(pageText()).not.toContain(words);
});

test("a schedule that is switched off does not stand in the way of the New Year's surprise", async () => {
  kept = { ...SETTINGS, schedule: { ...SETTINGS.schedule, enabled: false } };
  await open("special-days");
  expect(pageText()).toContain("The last ten seconds of the year");
  expect(pageText()).not.toContain("The schedule");
});

test("without a place, a day that needs one is said not to play", async () => {
  answers["GET /api/special-days"] = { body: { refusals: { valentines: "Choose a place first." } } };
  await open("special-days");
  expect(pageText()).toContain("This won't play. Choose a place first.");
});

test("a schedule that switches the display off at midnight lets the New Year's surprise finish", async () => {
  kept = { ...SETTINGS, schedule: { enabled: true, entries: [{ from: "00:00", to: "07:00", show: "off", brightness: 60 }] } };
  await open("special-days");
  expect(pageText()).toContain("The last ten seconds of the year");
  expect(pageText()).not.toContain("The schedule");
});

test("each switch of the special days changes its own day", async () => {
  await open("special-days");
  await click("New Year");
  await settle();
  expect(kept.special_days).toEqual({ ...SETTINGS.special_days, new_year: false });
});

const findSwitch = (name: string) => document.querySelector<HTMLButtonElement>(`[role="switch"][aria-label="${name}"]`)!;

test.each([
  ["Christmas", "christmas_decorations", "Snow and lights all day on 25 December"],
  ["Birthday decorations", "birthday_decorations", "Confetti all day on the birthday"],
] as const)("the decorations can be switched off and on again: %s", async (name, setting, note) => {
  kept = { ...SETTINGS, special_days: { ...SETTINGS.special_days, birthday: "2001-02-28" } };
  const before = kept.special_days;
  await open("special-days");
  expect(pageText()).toContain(note);
  expect(findSwitch(name).getAttribute("aria-checked")).toBe("true");
  await click(name);
  await settle();
  expect(kept.special_days).toEqual({ ...before, [setting]: false });
  expect(findSwitch(name).getAttribute("aria-checked")).toBe("false");
  await click(name);
  await settle();
  expect(kept.special_days).toEqual(before);
});

test("without a birthday its decorations cannot be switched, and the sheet says what is missing", async () => {
  const requests = await open("special-days");
  expect(findSwitch("Birthday decorations").disabled).toBe(true);
  expect(findSwitch("Christmas").disabled).toBe(false);
  expect(pageText()).toContain("Set the birthday first");
  await type("Birthday", "2001-02-28");
  await submit();
  await settle();
  expect(findSwitch("Birthday decorations").disabled).toBe(false);
  expect(pageText()).not.toContain("Set the birthday first");
  expect(requests.filter(({ method }) => method === "PATCH").map(({ body }) => body)).toEqual([
    { special_days: { birthday: "2001-02-28" } },
  ]);
});

test("a piece is played on request, or the display says beside it why it cannot", async () => {
  const REFUSED = "The display is off. Switch it on first.";
  answers["POST /api/display/special"] = { status: 409, body: { error: REFUSED } };
  const requests = await open("special-days");
  const played = () => requests.filter(({ method }) => method === "POST").map(({ body }) => body);
  // Without its date there is nothing to play
  await click("Play Birthday now");
  await click("Play New Year now");
  await settle();
  expect(played()).toEqual([{ piece: "new-year" }]);
  expect([sheetTitle(), refusal()]).toEqual(["Special days", REFUSED]);

  answers["POST /api/display/special"] = { body: STATUS.display };
  await click("Play New Year now");
  await settle();
  // Home is opened once the display's status speaks of the piece
  expect(sheetTitle()).toBe("Special days");
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 500))));
  expect(sheetTitle()).toBeNull();
  expect(window.location.hash).toBe("#/");
});

test("a login comes back to the sheet it was started from, once, and the page's address is plain again", async () => {
  answers["GET /api/spotify"] = { body: { configured: true, linked: false, account: "", error: "", playing: null } };
  window.history.replaceState(null, "", "#/settings/spotify?linked=0");
  await openPage("spotify", "linked=0");
  expect(sheetTitle()).toBe("Spotify");
  expect(refusal()).toBe("Spotify wasn't linked. Try again.");
  expect(window.location.hash).toBe("#/settings");

  await click("Done");
  await settle();
  expect(sheetTitle()).toBeNull();
});

test("without Spotify's app details there is nothing to tap", async () => {
  answers["GET /api/spotify"] = { body: { configured: false, linked: false, account: "", error: "", playing: null } };
  await open("spotify");
  expect(pageText()).toContain("Spotify isn't set up on this display.");
  expect([...document.querySelectorAll("button")].map((each) => each.textContent)).not.toContain("Link Spotify");
});

test("a podcast, which has no artist, is not said to be by nobody", async () => {
  const playing = { title: "Night Skies", artist: "", album: "", is_playing: true };
  answers["GET /api/spotify"] = { body: { configured: true, linked: true, account: "", error: "", playing } };
  await open("spotify");
  expect(pageText()).toContain("Playing Night Skies.");
});

test("a wrong current PIN is said, and the new one is kept", async () => {
  answers["PUT /api/pin"] = { status: 401, body: { error: "That PIN isn't right. Try again." } };
  await open("pin");
  await type("Current PIN", "1111");
  await type("New PIN", "5678");
  await type("New PIN again", "5678");
  await submit();
  await settle();
  expect(refusal()).toBe("That PIN isn't right. Try again.");
  expect([...document.querySelectorAll<HTMLInputElement>("input")].map(({ value }) => value)).toEqual(["", "5678", "5678"]);
  expect(gate.checkSession).not.toHaveBeenCalled();

  answers["PUT /api/pin"] = { body: {} };
  await type("Current PIN", "1234");
  await submit();
  await settle();
  expect(gate.checkSession).toHaveBeenCalledOnce();
  expect(sheetTitle()).toBeNull();
  expect(pageText()).toContain("PIN saved");
});

test("a first PIN is sent without a current one, and only when it was typed twice alike", async () => {
  gate.session = { ...gate.session, pin_set: false };
  answers["PUT /api/pin"] = { body: {} };
  const requests = await open("pin");
  const sent = () => requests.filter(({ method }) => method === "PUT").map(({ body }) => body);
  expect(pageText()).not.toContain("Current PIN");
  await type("New PIN, four digits", "5678");
  await type("New PIN again", "5679");
  await submit();
  expect(sent()).toEqual([]);
  expect(refusal()).toBe("The two new PINs are different.");
  await type("New PIN again", "5678");
  await submit();
  await settle();
  expect(sent()).toEqual([{ new: "5678" }]);
});

test("the PIN is only taken away from somebody who knows it", async () => {
  answers["DELETE /api/pin"] = { status: 401, body: { error: "That PIN isn't right. Try again." } };
  const requests = await open("remove-pin");
  await type("Current PIN", "1111");
  await submit();
  await settle();
  expect([sheetTitle(), refusal()]).toEqual(["Remove the PIN?", "That PIN isn't right. Try again."]);

  answers["DELETE /api/pin"] = { body: {} };
  await type("Current PIN", "1234");
  await submit();
  await settle();
  expect(requests.filter(({ method }) => method === "DELETE").map(({ body }) => body)).toEqual([
    { current: "1111" },
    { current: "1234" },
  ]);
  expect(gate.checkSession).toHaveBeenCalledOnce();
  expect(sheetTitle()).toBeNull();
});

test("a reset is asked about first, and the gates are told once it was accepted", async () => {
  answers["POST /api/device/reset"] = { status: 202, body: {} };
  await open("device");
  await click("Reset this display");
  await settle();
  expect(pageText()).toContain("forgets the Wi-Fi, Spotify, the PIN, the birthday and the anniversary");
  expect(gate.deviceWasReset).not.toHaveBeenCalled();
  await click("Reset");
  await settle();
  expect(gate.deviceWasReset).toHaveBeenCalledOnce();
  expect(sheetTitle()).toBeNull();
});

test("the preview's switches are offered only in the preview", async () => {
  await openPage();
  expect(document.querySelector("h1")!.textContent).toBe("Everything is working.");
  expect(pageText()).not.toContain("Preview");
});

test("the preview can pretend that it is another time, and go back to the real one", async () => {
  const switches = {
    music: false, offline: false, temperature_c: 48, clock_synced: true, storage_full: false, setup: "done", update: "none", now: "",
  };
  answers["GET /api/dev"] = { body: switches };
  answers["PATCH /api/dev"] = { body: switches };
  const requests = await open("preview");
  const sent = () => requests.filter(({ method }) => method === "PATCH").map(({ path, body }) => [path, body]);
  const box = () => document.querySelector<HTMLInputElement>('input[type="datetime-local"]')!;
  expect(box().value).toBe("");
  expect(pageText()).not.toContain("Clear");

  await type("Pretended time", "2026-12-25T08:00");
  expect(sent()).toEqual([]);
  await submit();
  await settle();
  expect(sent()).toEqual([["/api/dev", { now: "2026-12-25T08:00" }]]);
  expect(box().value).toBe("2026-12-25T08:00");

  await click("Clear pretended time");
  await settle();
  expect(sent().slice(1)).toEqual([["/api/dev", { now: "" }]]);
  expect(box().value).toBe("");
});
