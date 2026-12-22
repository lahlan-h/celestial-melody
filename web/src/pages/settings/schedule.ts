import type { ScheduleEntry } from "../../api/types";
import { findScheduleEntry } from "../../display/describeShowing";
import { formatTime } from "../../display/format";
import { LAYOUT_NAMES } from "../../display/options";

export const MAX_ENTRIES = 12;

const MINUTES_A_DAY = 24 * 60;
const TIME = /^([01]\d|2[0-3]):[0-5]\d$/;

const toTime = (minute: number): string => {
  const ofDay = minute % MINUTES_A_DAY;
  return `${String(Math.floor(ofDay / 60)).padStart(2, "0")}:${String(ofDay % 60).padStart(2, "0")}`;
};

const toMinute = (time: string): number => Number(time.slice(0, 2)) * 60 + Number(time.slice(3));

/** Names what an entry shows. */
export const nameShow = (show: ScheduleEntry["show"]): string => (show === "off" ? "Off" : LAYOUT_NAMES[show]);

/** Says what is wrong with an entry's times, or null when they are fine. */
export const findEntryProblem = ({ from, to }: Pick<ScheduleEntry, "from" | "to">): string | null => {
  if (!TIME.test(from)) return "Choose when it starts.";
  if (!TIME.test(to)) return "Choose when it ends.";
  if (from === to) return "It has to end at a different time than it starts.";
  return null;
};

/** Writes an entry's times, such as "10:30 pm to 7:00 am the next day". */
export const describeTimes = ({ from, to }: Pick<ScheduleEntry, "from" | "to">, isTwentyFourHour: boolean) =>
  `${formatTime(from, isTwentyFourHour)} to ${formatTime(to, isTwentyFourHour)}${to <= from ? " the next day" : ""}`;

/**
 * Says what an entry loses to the ones above it, or null when none of them is in its way. The display uses the
 * first entry that covers the time.
 */
export const describeOverlap = (
  entries: readonly ScheduleEntry[],
  index: number,
  isTwentyFourHour: boolean,
): string | null => {
  const entry = entries[index]!;
  const above = entries.slice(0, index);
  const start = toMinute(entry.from);
  const length = (toMinute(entry.to) - start + MINUTES_A_DAY) % MINUTES_A_DAY || MINUTES_A_DAY;

  const lost: { from: number; to: number }[] = [];
  for (let minute = start; minute < start + length; minute++) {
    if (!findScheduleEntry(above, toTime(minute))) continue;
    const last = lost.at(-1);
    if (last?.to === minute) last.to++;
    else lost.push({ from: minute, to: minute + 1 });
  }

  if (lost.length === 0) return null;
  if (lost[0]!.to - lost[0]!.from === length) return "Never used: the entries above it cover all of this time.";
  const parts = lost.map(
    ({ from, to }) => `${formatTime(toTime(from), isTwentyFourHour)} to ${formatTime(toTime(to), isTwentyFourHour)}`,
  );
  return `Not used from ${parts.join(" and ")}: an entry above it covers that.`;
};
