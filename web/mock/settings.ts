import type { DevSwitches, Forests, Piece, ReleaseNotes, ScheduleEntry, Settings, SpecialDaysReport, Spotify, UpdaterStatus, UpdatePhase } from "../src/api/types.ts";
import { image, json, Refusal, type Route } from "./http.ts";
import { paintCover, toPNG } from "./picture.ts";
import type { Scenario } from "./scenarios.ts";
import { displayTime, findEntry, measureAhead } from "./schedule.ts";
import type { World } from "./world.ts";
import { MELBOURNE } from "../src/pages/weather/mock.ts";

const VERSION = "0.4.0";
const NEXT_VERSION = "0.4.1";
const CURRENT_ID = "3f9a".repeat(16);
const NEXT_ID = "b71c".repeat(16);
const PREVIOUS_VERSION = "0.3.9";
// The version before is from the time when releases had none
const RELEASE_NOTES: Record<string, string[]> = {
  [VERSION]: ["Photos can now be put in order by dragging them.", "The weather page shows the coming week."],
  [NEXT_VERSION]: [
    "Each time in the schedule can now have its own brightness, for example dimmer at night.",
    "On an iPhone, a birthday or an anniversary can now be set in one go.",
  ],
};
const PREVIOUS_ID = "08de".repeat(16);

export interface SettingsWorld {
  settings: Settings;
  dev: Omit<DevSwitches, "now">;
  /** How far the clock that the display pretends to have is ahead of the real one, or 0. */
  clockAheadMs: number;
  spotify: { linked: boolean };
  /**
   * The entry of the schedule that a choice by hand stands over, or null. It holds until another entry's turn,
   * or none's.
   */
  overriddenEntry: ScheduleEntry | null;
  /** The entry that a brightness set by hand stands over, for as long. */
  dimmedOverEntry: ScheduleEntry | null;
  /** The piece for a special day that is playing, until it is over. */
  special: { piece: Piece; until: number } | null;
  update: {
    version: string;
    /** When the install that is under way began, or 0. */
    startedAt: number;
    checkingUntil: number;
    checkedAt: string;
    lastResult: UpdaterStatus["last_result"];
    /** When going back to the version before is over, or 0. */
    revertedAt: number;
  };
}

/** The display's forests, in its order. */
export const FORESTS = ["fern-hollow", "golden-bend", "moon-ring", "giants-at-dawn", "hollow-log", "fallen-giant"];

const DEFAULTS: Settings = {
  brightness: 60,
  layout: "planets",
  power: "on",
  switched_off_at: null,
  planets: {
    view: "planets",
    orbits: true,
    trails: false,
    corners: ["date", "temperature", "weather", "moon"],
    book_corners: ["none", "none", "none", "none"],
    christmas_countdown: "none",
  },
  forest: {
    background: FORESTS[0]!,
    clock_shown: true,
    clock_position: "bottom",
    clock_size: "medium",
    clock_color: "cream",
    clock_seconds: false,
    clock_date: false,
  },
  garden: { clock_shown: true, count_shown: true },
  photos: { overlay: "none", interval_seconds: 30, order: "ordered", transition: "crossfade", info_every: 0 },
  clock: { twenty_four_hour: false },
  weather: { place: null, units: "celsius" },
  music: { takes_over: true },
  schedule: { enabled: false, entries: [] },
  special_days: {
    birthday: null,
    anniversary: null,
    valentines: true,
    new_year: true,
    christmas_decorations: true,
    birthday_decorations: true,
  },
  test_pattern: "",
};

const FAILED_UPDATE: UpdaterStatus["last_result"] = {
  at: new Date(Date.now() - 3_600_000).toISOString(),
  result: "rolled_back",
  reason: "the panel did not answer the new version",
  from_version: VERSION,
  to_version: NEXT_VERSION,
};

export const createSettings = (scenario: Scenario): SettingsWorld => ({
  settings: scenario.isFresh
    ? structuredClone(DEFAULTS)
    : {
        ...structuredClone(DEFAULTS),
        layout: "photos",
        weather: { place: MELBOURNE, units: "celsius" },
        schedule: {
          enabled: scenario.clock !== undefined,
          entries: scenario.isEmpty
            ? []
            : [{ from: "22:30", to: "07:00", show: "off", brightness: DEFAULTS.brightness }],
        },
        test_pattern: scenario.isTestPatternOn ? "gradient" : "",
      },
  dev: {
    music: scenario.isMusicOn ?? false,
    offline: scenario.isOffline ?? false,
    temperature_c: scenario.temperatureCelsius ?? 48,
    clock_synced: true,
    storage_full: scenario.isStorageFull ?? false,
    setup: scenario.setup ?? "done",
    update: scenario.update ?? "none",
  },
  clockAheadMs: 0,
  overriddenEntry: null,
  dimmedOverEntry: null,
  special: null,
  spotify: { linked: !scenario.isFresh && !scenario.isSpotifyMissing },
  update: {
    version: VERSION,
    startedAt: scenario.update === "installing" ? Date.now() : 0,
    checkingUntil: 0,
    checkedAt: scenario.update ? new Date(Date.now() - 20 * 60_000).toISOString() : "",
    lastResult: scenario.update === "failed" ? FAILED_UPDATE : null,
    revertedAt: 0,
  },
});

// How far an install is after so many seconds. While it switches the display does not answer at all.
const INSTALL: readonly { until: number; phase: UpdatePhase }[] = [
  { until: 2, phase: "preparing" },
  { until: 10, phase: "downloading" },
  { until: 12, phase: "verifying" },
  { until: 15, phase: "testing" },
  { until: 17, phase: "switching" },
  { until: 23, phase: "switching" },
  { until: 29, phase: "confirming" },
];
const SILENT_FROM = 17;
const SILENT_UNTIL = 23;

const REVERT_MS = 9_000;
// Long enough after the request for its answer and one more status
const REVERT_SILENT_MS = 7_000;

const installSeconds = ({ settings }: World) =>
  settings.update.startedAt === 0 ? null : (Date.now() - settings.update.startedAt) / 1_000;

/** Whether the display is between the two versions, and so answers nothing. */
export const isRestarting = (world: World): boolean => {
  const { revertedAt } = world.settings.update;
  if (Date.now() < revertedAt) return Date.now() > revertedAt - REVERT_SILENT_MS;
  const seconds = installSeconds(world);
  return seconds !== null && seconds >= SILENT_FROM && seconds < SILENT_UNTIL;
};

const readPhase = (world: World): UpdatePhase => {
  const { update } = world.settings;
  if (update.revertedAt !== 0) {
    if (Date.now() < update.revertedAt) return "reverting";
    const from = update.version;
    update.version = from === VERSION ? PREVIOUS_VERSION : VERSION;
    update.revertedAt = 0;
    update.lastResult = {
      at: new Date().toISOString(), result: "installed", reason: "reverted by the user", from_version: from, to_version: update.version,
    };
  }
  const seconds = installSeconds(world);
  if (seconds === null) return Date.now() < update.checkingUntil ? "checking" : "idle";

  if (seconds >= SILENT_UNTIL) update.version = NEXT_VERSION;
  const step = INSTALL.find(({ until }) => seconds < until);
  if (step) return step.phase;

  update.startedAt = 0;
  update.lastResult = {
    at: new Date().toISOString(), result: "installed", reason: "", from_version: VERSION, to_version: NEXT_VERSION,
  };
  world.settings.dev.update = "none";
  return "idle";
};

export const updaterStatus = (world: World): UpdaterStatus => {
  const { settings } = world;
  const phase = readPhase(world);
  const { update, dev } = settings;
  const isNew = update.version === NEXT_VERSION;
  return {
    version: update.version,
    running: { id: isNew ? NEXT_ID : CURRENT_ID, slot: "current" },
    current: isNew ? NEXT_ID : CURRENT_ID,
    previous: isNew ? CURRENT_ID : PREVIOUS_ID,
    pending: phase === "confirming" ? NEXT_ID : "",
    data_usable: !world.scenario.isReadOnly && !world.scenario.isForgetful,
    data_mounted: !world.scenario.isForgetful,
    phase,
    available: !isNew && dev.update !== "none" ? { id: NEXT_ID, version: NEXT_VERSION, notes: RELEASE_NOTES[NEXT_VERSION] } : null,
    checked_at: update.checkedAt,
    last_result: update.lastResult,
    error: dev.offline && update.checkedAt !== "" ? "the update server could not be reached" : "",
  };
};

const releaseNotes = (world: World): ReleaseNotes => {
  const { version } = updaterStatus(world);
  return { version, notes: RELEASE_NOTES[version] ?? [] };
};

const requireIdle = (world: World) => {
  if (readPhase(world) !== "idle") throw new Refusal(409, "the updater is busy");
};

const LAYOUTS = ["planets", "weather", "forest", "garden", "photos", "now-playing"];
const WIDGETS = ["none", "date", "temperature", "weather", "high-low", "sunrise", "sunset", "moon"];
const BOOK_WIDGETS = ["none", "books-read", "books-target", "books-left"];
const COUNTDOWN_CORNERS = ["none", "top-left", "top-right", "bottom-left", "bottom-right"];
const CLOCK_POSITIONS = [
  "top-left", "top", "top-right", "left", "middle", "right", "bottom-left", "bottom", "bottom-right",
];
const CLOCK_COLORS = ["cream", "white", "gold", "ember", "leaf", "aqua", "rose", "lilac"];
const DATE = /^\d{4}-\d\d-\d\d$/;
const TIME = /^([01]\d|2[0-3]):[0-5]\d$/;
const DATE_AND_TIME = /^\d{4}-\d\d-\d\dT\d\d:\d\d$/;

const isWhole = (value: unknown, from: number, to: number) =>
  Number.isInteger(value) && Number(value) >= from && Number(value) <= to;

/** The name of the first field that is wrong, or null. */
const findWrongField = (settings: Settings): string | null => {
  const { brightness, layout, power, planets, forest, photos, weather, schedule, special_days } = settings;
  if (!isWhole(brightness, 1, 100)) return "brightness must be a whole number from 1 to 100";
  if (!LAYOUTS.includes(layout)) return "layout is not one the display has";
  if (!["on", "off"].includes(power)) return "power is not one of its choices";
  if (!["planets", "galaxy"].includes(planets.view)) return "planets.view is not one of its choices";
  if (planets.corners.length !== 4 || !planets.corners.every((widget) => WIDGETS.includes(widget))) {
    return "planets.corners must be four of the widgets there are";
  }
  if (planets.book_corners.length !== 4 || !planets.book_corners.every((widget) => BOOK_WIDGETS.includes(widget))) {
    return "planets.book_corners must be four of the widgets that count books";
  }
  if (!COUNTDOWN_CORNERS.includes(planets.christmas_countdown)) {
    return "planets.christmas_countdown is not one of its choices";
  }
  if (!FORESTS.includes(forest.background)) return "forest.background is not one the display has";
  if (!CLOCK_POSITIONS.includes(forest.clock_position)) return "forest.clock_position is not one of its choices";
  if (!["small", "medium", "large"].includes(forest.clock_size)) return "forest.clock_size is not one of its choices";
  if (!CLOCK_COLORS.includes(forest.clock_color)) return "forest.clock_color is not one of its choices";
  if (!["none", "clock", "clock-weather"].includes(photos.overlay)) return "photos.overlay is not one of its choices";
  if (!isWhole(photos.interval_seconds, 5, 3_600)) return "photos.interval_seconds must be from 5 to 3600";
  if (!["ordered", "shuffled"].includes(photos.order)) return "photos.order is not one of its choices";
  if (!["crossfade", "fade", "cut"].includes(photos.transition)) return "photos.transition is not one of its choices";
  if (!isWhole(photos.info_every, 0, 100)) return "photos.info_every must be from 0 to 100";
  if (!["celsius", "fahrenheit"].includes(weather.units)) return "weather.units is not one of its choices";
  if (schedule.entries.length > 12) return "schedule.entries holds at most 12";
  for (const name of ["birthday", "anniversary"] as const) {
    const date = special_days[name];
    if (date === null) continue;
    if (!DATE.test(date) || Number.isNaN(Date.parse(date))) return `special_days.${name} must be a date or null`;
    if (date < "1900") return `special_days.${name} must be in the year 1900 or later`;
    if (Date.parse(date) > Date.now()) return `special_days.${name} must not be in the future`;
  }
  const wrong = schedule.entries.findIndex(
    ({ from, to, show, brightness: entryBrightness }) =>
      !TIME.test(from) || !TIME.test(to) || ![...LAYOUTS, "off"].includes(show) || !isWhole(entryBrightness, 1, 100),
  );
  return wrong === -1
    ? null
    : `schedule.entries[${wrong}] is not a from, a to, something to show and a brightness from 1 to 100`;
};

type GivenEntry = Omit<ScheduleEntry, "brightness"> & Partial<ScheduleEntry>;

/** Gives the entries without a brightness the display's own. */
const fillBrightness = (entries: GivenEntry[], brightness: number): ScheduleEntry[] =>
  entries.map((entry) => ({ brightness, ...entry }));

// The forecast of a new place takes the display a moment to fetch
const isPlaceChosen = ({ weather }: Record<string, unknown>) =>
  typeof weather === "object" && weather !== null && "place" in weather && weather.place !== null;

export const patchSettings = (world: World, patch: Record<string, unknown>): Settings => {
  if (world.settings.dev.storage_full) {
    throw new Refusal(507, "The display's memory card is full, so the change could not be saved.");
  }
  const patched = structuredClone(world.settings.settings) as unknown as Record<string, unknown>;
  for (const [name, value] of Object.entries(patch)) {
    if (!(name in patched)) throw new Refusal(400, `There is no setting named ${name}.`);
    if (name === "schedule") {
      const { was, ...schedule } = value as { was?: GivenEntry[]; entries?: GivenEntry[] };
      const { brightness, schedule: current } = world.settings.settings;
      const write = (entries: GivenEntry[]) => JSON.stringify(fillBrightness(entries, brightness));
      if (was && write(was) !== write(current.entries)) {
        throw new Refusal(409, "The schedule was just changed on another phone. Here it is as it is now.");
      }
      const own = (patch.brightness as number | undefined) ?? brightness;
      patched.schedule = { ...current, ...schedule, entries: fillBrightness(schedule.entries ?? current.entries, own) };
      continue;
    }
    const isGroup = typeof value === "object" && value !== null && !Array.isArray(value);
    patched[name] = isGroup ? { ...(patched[name] as object), ...value } : value;
  }
  const wrongField = findWrongField(patched as unknown as Settings);
  if (wrongField !== null) throw new Refusal(400, wrongField);
  if (world.scenario.isReadOnly) {
    // What shows on the panel follows all the same
    for (const name of ["power", "brightness", "layout", "test_pattern"]) {
      if (name in patch) Object.assign(world.settings.settings, { [name]: patch[name] });
    }
    throw new Refusal(507, "The display couldn't save this to its storage.");
  }
  world.settings.settings = patched as unknown as Settings;
  if (patch.power !== undefined) {
    world.settings.settings.switched_off_at = patch.power === "off" ? displayTime(world) : null;
    const entry = findEntry(world);
    world.settings.overriddenEntry = patch.power === "on" && entry?.show === "off" ? entry : null;
  }
  if (patch.schedule !== undefined) world.settings.dimmedOverEntry = null;
  else if (patch.brightness !== undefined) world.settings.dimmedOverEntry = findEntry(world);
  if (isPlaceChosen(patch)) world.weather.awaitedUntil = Date.now() + 4_000;
  return world.settings.settings;
};

const spotifyStatus = ({ settings, scenario }: World): Spotify => ({
  configured: !scenario.isSpotifyMissing,
  linked: settings.spotify.linked,
  account: settings.spotify.linked ? "Stargazer" : "",
  error: settings.dev.offline ? "Can't reach Spotify. The display will keep trying." : "",
  playing: settings.dev.music && settings.spotify.linked
    ? { title: "Saturn Return", artist: "The Mock Orchestra", album: "Orbits", is_playing: true }
    : null,
});

const readDev = (world: World): DevSwitches => ({
  ...world.settings.dev,
  now: world.settings.clockAheadMs === 0 ? "" : displayTime(world).slice(0, 16),
});

/** Sets the display's clock, which then runs on from there. The weather keeps to the real time. */
const pretendNow = (world: World, wanted: unknown) => {
  if (wanted === "") {
    world.settings.clockAheadMs = 0;
    return;
  }
  if (typeof wanted !== "string" || !DATE_AND_TIME.test(wanted) || Number.isNaN(Date.parse(wanted))) {
    throw new Refusal(400, "now must be a time such as 2026-12-25T08:00, or empty.");
  }
  world.settings.clockAheadMs = measureAhead(world, wanted);
};

const patchDev = (world: World, { now, ...patch }: Record<string, unknown>): DevSwitches => {
  const { settings, access } = world;
  if (now !== undefined) pretendNow(world, now);
  Object.assign(settings.dev, patch);
  if (patch.setup !== undefined) access.setup = settings.dev.setup;
  if (patch.update === "installing") settings.update.startedAt = Date.now();
  if (patch.update === "failed") settings.update.lastResult = FAILED_UPDATE;
  return readDev(world);
};

const specialDaysReport = ({ settings: { settings } }: World): SpecialDaysReport => {
  const { anniversary, valentines } = settings.special_days;
  const reason = settings.weather.place === null && "Choose a place for the weather first: this piece shows the sky above it.";
  return {
    refusals: {
      ...(reason && anniversary !== null && { anniversary: reason }),
      ...(reason && valentines && { valentines: reason }),
    },
  };
};

export const settingsRoutes: Route[] = [
  json("GET", "/api/settings", ({ world }) => world.settings.settings),
  json("PATCH", "/api/settings", ({ world, body }) => patchSettings(world, body)),

  json("GET", "/api/forests", (): Forests => ({ backgrounds: FORESTS })),

  json("GET", "/api/release-notes", ({ world }) => releaseNotes(world)),

  json("GET", "/api/special-days", ({ world }) => specialDaysReport(world)),

  json("GET", "/api/spotify", ({ world }) => spotifyStatus(world)),
  // The real one goes to Spotify; here the login succeeds at once
  json("POST", "/api/spotify/login", () => ({ url: "/api/spotify/callback?code=mock&state=mock" })),
  {
    method: "GET",
    path: "/api/spotify/callback",
    answer: ({ world, query }) => {
      world.settings.spotify.linked = query.has("code");
      const scenario = query.get("scenario");
      const page = scenario ? `/?scenario=${encodeURIComponent(scenario)}` : "/";
      const headers = { Location: `${page}#/settings/spotify?linked=${query.has("code") ? 1 : 0}` };
      return { status: 302, headers, body: "" };
    },
  },
  json("POST", "/api/spotify/unlink", ({ world }) => {
    world.settings.spotify.linked = false;
    world.settings.dev.music = false;
    return {};
  }),
  image("/api/spotify/cover", ({ world }) => {
    if (!world.settings.dev.music) throw new Refusal(404, "Nothing is playing.");
    return { type: "image/png", bytes: toPNG(paintCover, 300, 300) };
  }),

  json("POST", "/api/update/check", ({ world }) => {
    requireIdle(world);
    world.settings.update.checkingUntil = Date.now() + 1_500;
    world.settings.update.checkedAt = new Date().toISOString();
    return updaterStatus(world);
  }, 202),
  json("POST", "/api/update/install", ({ world }) => {
    requireIdle(world);
    if (updaterStatus(world).available === null) throw new Refusal(409, "there is nothing newer to install");
    world.settings.update.startedAt = Date.now();
    return updaterStatus(world);
  }, 202),
  json("POST", "/api/update/revert", ({ world }) => {
    requireIdle(world);
    world.settings.update.revertedAt = Date.now() + REVERT_MS;
    return updaterStatus(world);
  }, 202),

  json("POST", "/api/device/reset", ({ world }) => {
    world.access.pin = null;
    world.access.setup = "needed";
    world.settings.spotify.linked = false;
    Object.assign(world.settings.settings.special_days, { birthday: null, anniversary: null });
    return {};
  }, 202),

  json("GET", "/api/dev", ({ world }) => readDev(world)),
  json("PATCH", "/api/dev", ({ world, body }) => patchDev(world, body)),
];
