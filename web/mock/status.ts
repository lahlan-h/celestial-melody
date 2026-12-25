import type { DisplayStatus, Layout, Piece, Status } from "../src/api/types.ts";
import type { MockPhoto } from "../src/pages/photos/mock.ts";
import { json, Refusal, type Route } from "./http.ts";
import { displayTime, findEntry, findNextChange, isByHand, isCountdownOffered, readBrightness, readZone } from "./schedule.ts";
import { patchSettings, updaterStatus } from "./settings.ts";
import type { World } from "./world.ts";

const GIGABYTE = 1024 ** 3;
const MEGABYTE = 1024 ** 2;
// The test patterns in internal/scene
const SCENES = ["grey", "white", "gradient", "checker", "bars", "sweep", "scroll", "startup"];

/** The photos the slideshow goes through and the one it is at, moved on if its time is over. */
export const rotation = (world: World): { photos: (MockPhoto & { albumId: string })[]; index: number } => {
  const photos = world.photos.albums
    .filter((album) => album.in_rotation)
    .flatMap((album) => album.photos.map((photo) => ({ ...photo, albumId: album.id })));
  const { slideshow } = world;
  const interval = world.settings.settings.photos.interval_seconds * 1_000;
  if (!slideshow.paused && Date.now() - slideshow.shownSince > interval) {
    slideshow.index++;
    slideshow.shownSince = Date.now();
  }
  return { photos, index: photos.length === 0 ? 0 : slideshow.index % photos.length };
};

const chooseShowing = (world: World): Pick<DisplayStatus, "showing" | "because"> => {
  const { settings, dev, special } = world.settings;
  if (dev.temperature_c >= 80) return { showing: "off", because: "heat" };
  if (settings.test_pattern !== "") return { showing: "test", because: "test" };

  const entry = isByHand(world) ? null : findEntry(world);
  if (settings.power === "off") return { showing: "off", because: "power" };
  if (entry?.show === "off") return { showing: "off", because: "schedule" };
  if (special && Date.now() < special.until) return { showing: "special", because: "special" };
  if (Date.now() < world.weather.previewedUntil) return { showing: "weather", because: "forecast" };
  if (dev.music && settings.music.takes_over) return { showing: "now-playing", because: "music" };

  const layout = entry?.show ?? settings.layout;
  if (layout === "photos" && rotation(world).photos.length === 0) {
    return { showing: "planets", because: "no-photos" };
  }
  return { showing: layout, because: entry ? "schedule" : "chosen" };
};

export const displayStatus = (world: World): DisplayStatus => {
  const { settings } = world.settings;
  const what = chooseShowing(world);
  const { photos, index } = rotation(world);
  const photo = what.showing === "photos" ? photos[index] : undefined;
  // A layout that something else shows in place of is no change
  const toSeen = (show: Layout | "off") => {
    if (show === "off") return show;
    if (what.because === "music") return "now-playing";
    return show === "photos" && photos.length === 0 ? "planets" : show;
  };
  const due = findEntry(world)?.show;
  const shown = settings.power === "off" ? "off" : toSeen((isByHand(world) ? undefined : due) ?? settings.layout);
  return {
    ...what,
    ...findNextChange(world, shown, toSeen),
    by_hand: due !== undefined && toSeen(due) !== shown,
    layout: settings.layout,
    paused: world.slideshow.paused,
    photo: photo
      ? {
          id: photo.id,
          album_id: photo.albumId,
          album_name: world.photos.albums.find((album) => album.id === photo.albumId)!.name,
        }
      : null,
    // The simulated slideshow goes from photo to photo
    between: "",
    piece: what.showing === "special" ? world.settings.special!.piece : "",
    brightness: readBrightness(world),
    christmas_countdown_offered: isCountdownOffered(world),
    scene: settings.test_pattern,
    scenes: SCENES,
  };
};

const fullStatus = (world: World): Status => {
  const { scenario, settings, photos } = world;
  const updater = updaterStatus(world);
  const isWarm = settings.dev.temperature_c >= 75;
  const isOff = settings.dev.temperature_c >= 80;
  const photoCount = photos.albums.reduce((sum, album) => sum + album.photos.length, 0);
  const isFull = settings.dev.storage_full;
  const seconds = (Date.now() - world.startedAt) / 1_000;

  return {
    version: updater.version,
    uptime_seconds: seconds + 3_700,
    ready: true,
    network: {
      online: true,
      internet: !settings.dev.offline,
      address: "192.168.1.20",
      wifi: { ssid: "The Observatory", signal_dbm: -58 },
    },
    time: {
      now: displayTime(world),
      zone: readZone(world),
      synced: settings.dev.clock_synced,
    },
    storage: {
      directory: scenario.isForgetful ? "/run/celestial/volatile" : "/data/app",
      read_only: (scenario.isReadOnly || scenario.isForgetful) ?? false,
      total_bytes: 28.4 * GIGABYTE,
      free_bytes: isFull ? 140 * MEGABYTE : 24.1 * GIGABYTE,
      photos_bytes: photoCount * 74_000,
      photo_count: photoCount,
    },
    display: displayStatus(world),
    thermal: {
      stage: isOff ? "off" : isWarm ? "dimming" : "normal",
      brightness_cap_percent: isOff ? 0 : isWarm ? 50 : 100,
      panel_off: isOff,
    },
    device: {
      temperature_celsius: { value: settings.dev.temperature_c + 0.4 },
      uptime_seconds: { value: seconds + (scenario.isFresh ? 190 : 273_900) },
      memory: { value: { total_bytes: 415 * MEGABYTE, available_bytes: 212 * MEGABYTE } },
      load: { value: { one: 0.42, five: 0.38, fifteen: 0.35 } },
      disk: { value: { total_bytes: 28.4 * GIGABYTE, free_bytes: 24.1 * GIGABYTE } },
      throttle: { unavailable: "this kernel does not report it" },
      under_voltage: { value: false },
      wifi: { value: { interface: "wlan0", signal_dbm: -58 } },
    },
    panel: { connected: true, answered_ratio: 1, lit: true, simulated: true, last_disconnect: "", hello: null, stats: null },
    updater: { status: updater, error: "" },
  };
};

const steerSlideshow = (world: World, action: unknown): DisplayStatus => {
  const { slideshow } = world;
  const { photos, index } = rotation(world);
  switch (action) {
    case "pause":
    case "resume":
      slideshow.paused = action === "pause";
      break;
    case "next":
    case "previous":
      slideshow.index = index + (action === "next" ? 1 : photos.length - 1);
      break;
    default:
      throw new Refusal(400, "The action must be pause, resume, next or previous.");
  }
  slideshow.shownSince = Date.now();
  return displayStatus(world);
};

const PIECE_LASTS_MS = 15_000;
const isPiece = (value: unknown): value is Piece =>
  ["birthday", "anniversary", "valentines", "new-year"].includes(value as string);

const playPiece = (world: World, piece: unknown): DisplayStatus => {
  const { settings, dev } = world.settings;
  if (!isPiece(piece)) throw new Refusal(400, "piece must be one of birthday, anniversary, valentines or new-year.");
  const { showing } = chooseShowing(world);
  if (showing === "off") throw new Refusal(409, "The display is off. Switch it on first.");
  if (showing === "test") throw new Refusal(409, "The display is showing a test pattern. End that first.");
  if (!dev.clock_synced) throw new Refusal(409, "The display doesn't know the date yet. It asks the internet for it.");
  if ((piece === "birthday" || piece === "anniversary") && settings.special_days[piece] === null) {
    throw new Refusal(409, `Set the date of the ${piece} first.`);
  }
  if ((piece === "anniversary" || piece === "valentines") && settings.weather.place === null) {
    throw new Refusal(409, "Choose a place for the weather first: this piece shows the sky above it.");
  }
  world.settings.special = { piece, until: Date.now() + PIECE_LASTS_MS };
  return displayStatus(world);
};

export const statusRoutes: Route[] = [
  json("GET", "/api/status", ({ world }) => fullStatus(world)),
  json("POST", "/api/display/slideshow", ({ world, body }) => steerSlideshow(world, body.action)),
  json("POST", "/api/display/special", ({ world, body }) => playPiece(world, body.piece)),
  json("DELETE", "/api/display/special", ({ world }) => {
    world.settings.special = null;
    return displayStatus(world);
  }),
  json("POST", "/api/display", ({ world, body }) => {
    const { layout, brightness } = body;
    patchSettings(world, {
      ...(layout !== undefined && { layout, power: "on" }),
      ...(brightness !== undefined && { brightness }),
    });
    if (layout !== undefined) {
      world.settings.special = null;
      const entry = findEntry(world);
      world.settings.overriddenEntry = entry?.show === (layout as Layout) ? null : entry;
    }
    if (typeof body.scene === "string") world.settings.settings.test_pattern = body.scene;
    return displayStatus(world);
  }),
];
