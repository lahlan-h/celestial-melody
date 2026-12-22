import type { DisplayStatus, ScheduleEntry, Settings } from "../api/types";

const isWithin = (time: string, { from, to }: ScheduleEntry): boolean =>
  // An entry whose end is not after its start crosses midnight
  from < to ? from <= time && time < to : time >= from || time < to;

/** The schedule's entry that is in force, as the display picks it: the first one that covers the time. */
export const findScheduleEntry = (entries: readonly ScheduleEntry[], time: string): ScheduleEntry | undefined =>
  entries.find((entry) => isWithin(time, entry));

/**
 * Whether the panel is on, for the switch and LivePicture's isOn. A tap on the switch counts at once: the settings
 * change then, and the status a moment later. Undefined while nobody knows.
 */
export const isDisplayOn = (
  display: Pick<DisplayStatus, "showing" | "because"> | undefined,
  settings: Pick<Settings, "power"> | undefined,
): boolean | undefined => {
  if (!display || !settings) return undefined;
  if (settings.power === "off") return false;
  return display.showing !== "off" || display.because === "power";
};
