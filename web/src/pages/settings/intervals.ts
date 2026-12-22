import { formatCount } from "../../display/format";

// The display takes any number of seconds from 5 to 3600. A slider over all of them could not be set to "30
// seconds" with a thumb, so it stops at the ones people ask for.
const STOPS: readonly number[] = [5, 10, 15, 20, 30, 45, 60, 120, 180, 300, 600, 900, 1_800, 3_600];

/** The slider's stops, with the present interval among them even if it was chosen some other way. */
export const listIntervals = (seconds: number): readonly number[] =>
  STOPS.includes(seconds) ? STOPS : [...STOPS, seconds].sort((one, other) => one - other);

/** Writes how long a photo is shown, such as "30 seconds" or "1 minute 30 seconds". */
export const formatInterval = (seconds: number): string => {
  if (seconds === 3_600) return "1 hour";
  const minutes = Math.floor(seconds / 60);
  const rest = seconds % 60;
  return [minutes > 0 && formatCount(minutes, "minute"), rest > 0 && formatCount(rest, "second")]
    .filter(Boolean)
    .join(" ");
};
