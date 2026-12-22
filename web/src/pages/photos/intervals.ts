import type { Choice } from "../../components/SelectRow";
import { formatInterval } from "../../display/format";

const MINUTE = 60;
const HOUR = 60 * MINUTE;

const INTERVALS: readonly number[] = [5, 10, 30, MINUTE, 5 * MINUTE, HOUR];
const PHOTO_COUNTS: readonly number[] = [0, 3, 5, 10, 20];

const capitalise = (text: string) => text.charAt(0).toUpperCase() + text.slice(1);

const describePhotoCount = (count: number): string => {
  if (count === 0) return "Never";
  return count === 1 ? "Every photo" : `Every ${count} photos`;
};

/** The numbers offered, with the present one in its place among them even if it was set some other way. */
const offer = (
  offered: readonly number[],
  present: number,
  describe: (value: number) => string,
): readonly Choice<number>[] =>
  [...new Set([...offered, present])]
    .sort((one, other) => one - other)
    .map((value) => ({ value, name: describe(value) }));

/** How long each photo can be shown. */
export const listIntervals = (present: number) =>
  offer(INTERVALS, present, (seconds) => capitalise(formatInterval(seconds)));

/** After how many photos the other screens can come between them. */
export const listPhotoCounts = (present: number) => offer(PHOTO_COUNTS, present, describePhotoCount);
