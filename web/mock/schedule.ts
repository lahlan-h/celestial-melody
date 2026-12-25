import type { Layout, ScheduleEntry } from "../src/api/types.ts";
import type { World } from "./world.ts";

const DEFAULT_ZONE = "Australia/Melbourne";

export const readZone = ({ settings }: World): string => settings.settings.weather.place?.timezone ?? DEFAULT_ZONE;

/** A moment as RFC 3339, with the offset of the zone. */
const writeTime = (moment: number, zone: string): string => {
  const parts = Object.fromEntries(
    new Intl.DateTimeFormat("en-GB", {
      timeZone: zone, year: "numeric", month: "2-digit", day: "2-digit",
      hour: "2-digit", minute: "2-digit", second: "2-digit", timeZoneName: "longOffset",
    })
      .formatToParts(moment)
      .map(({ type, value }) => [type, value]),
  );
  const offset = parts.timeZoneName!.replace("GMT", "") || "+00:00";
  return `${parts.year}-${parts.month}-${parts.day}T${parts.hour}:${parts.minute}:${parts.second}${offset}`;
};

/** The time at the display. */
export const displayTime = (world: World): string => {
  const { clockAheadMs } = world.settings;
  const time = writeTime(Date.now() + clockAheadMs, readZone(world));
  const { clock } = world.scenario;
  return clock === undefined || clockAheadMs !== 0 ? time : `${time.slice(0, 11)}${clock}${time.slice(16)}`;
};

/** How far the real time is behind a time of the display's own clock, "YYYY-MM-DDTHH:MM". */
export const measureAhead = (world: World, wanted: string): number => {
  const offset = writeTime(Date.parse(`${wanted}Z`), readZone(world)).slice(19);
  return Date.parse(`${wanted}:00${offset}`) - Date.now();
};

/** Whether the display counts the days until Christmas: from 30 November to 24 December. */
export const isCountdownOffered = (world: World): boolean => {
  const day = displayTime(world).slice(5, 10);
  return world.settings.dev.clock_synced && day >= "11-30" && day <= "12-24";
};

const findEntryAt = ({ settings }: World, time: string): ScheduleEntry | null => {
  const { enabled, entries } = settings.settings.schedule;
  if (!enabled) return null;
  return entries.find(({ from, to }) => (from < to ? from <= time && time < to : time >= from || time < to)) ?? null;
};

/** The entry of the schedule whose turn it is, or null. */
export const findEntry = (world: World): ScheduleEntry | null =>
  findEntryAt(world, displayTime(world).slice(11, 16));

const isItsTurn = (world: World, overridden: ScheduleEntry | null): boolean => {
  const entry = findEntry(world);
  return entry !== null && entry.from === overridden?.from && entry.to === overridden.to;
};

/** Whether what was chosen by hand is still standing over the entry whose turn it is. */
export const isByHand = (world: World): boolean => isItsTurn(world, world.settings.overriddenEntry);

/** The brightness in force: that of the entry whose turn it is, unless it shows nothing or was overruled by hand. */
export const readBrightness = (world: World): number => {
  const entry = findEntry(world);
  const isOverruled = isByHand(world) || isItsTurn(world, world.settings.dimmedOverEntry);
  return entry === null || entry.show === "off" || isOverruled ? world.settings.settings.brightness : entry.brightness;
};

const DAY_MINUTES = 24 * 60;

/** When the schedule next alters what is seen, and to what. What is seen can be another screen than the one due. */
export const findNextChange = (
  world: World,
  shown: Layout | "off",
  toSeen: (show: Layout | "off") => Layout | "off",
): { until: string | null; then: Layout | "off" | null } => {
  const now = displayTime(world);
  const minutesNow = Number(now.slice(11, 13)) * 60 + Number(now.slice(14, 16));
  const present = findEntry(world);
  let isStillItsTurn = true;
  for (let ahead = 1; ahead <= DAY_MINUTES; ahead++) {
    const minutes = (minutesNow + ahead) % DAY_MINUTES;
    const time = `${String(Math.floor(minutes / 60)).padStart(2, "0")}:${String(minutes % 60).padStart(2, "0")}`;
    const entry = findEntryAt(world, time);
    const then = toSeen(entry?.show ?? world.settings.settings.layout);
    if (entry !== present) isStillItsTurn = false;
    // What was chosen by hand stands over one turn of an entry, and not over its next
    if (isStillItsTurn || then === shown) continue;
    const day = new Date(`${now.slice(0, 10)}T00:00:00Z`);
    if (minutesNow + ahead >= DAY_MINUTES) day.setUTCDate(day.getUTCDate() + 1);
    return { until: `${day.toISOString().slice(0, 10)}T${time}:00${now.slice(19)}`, then };
  }
  return { until: null, then: null };
};
