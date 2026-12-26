import type { Reading } from "../api/types";

/**
 * Writes an "HH:MM" as the display's clock does: "07:00", or "7 am" and "10:30 pm". The two parts of a 12-hour time
 * never come apart at the end of a line.
 */
export const formatTime = (time: string, isTwentyFourHour: boolean): string => {
  if (isTwentyFourHour) return time;
  const [hours = 0, minutes = 0] = time.split(":").map(Number);
  const past = minutes === 0 ? "" : `:${String(minutes).padStart(2, "0")}`;
  return `${hours % 12 || 12}${past}\u00a0${hours < 12 ? "am" : "pm"}`;
};

/**
 * The "HH:MM" of an RFC 3339 time as written, which for the display's times is the display's own zone. A Date
 * would turn it into the phone's.
 */
export const readTime = (at: string): string => at.slice(11, 16);

export const capitalise = (words: string): string => `${words.charAt(0).toUpperCase()}${words.slice(1)}`;

/** Writes a count with its noun, such as "1 photo" or "12 photos". */
export const formatCount = (amount: number, unit: string, units = `${unit}s`) =>
  `${amount} ${amount === 1 ? unit : units}`;

const MINUTE = 60;
const HOUR = 60 * MINUTE;
const DAY = 24 * HOUR;

/** Writes a length of time in its two largest units, such as "3 days 4 hours". */
export const formatDuration = (seconds: number): string => {
  if (seconds < MINUTE) return "Less than a minute";
  if (seconds < HOUR) return formatCount(Math.floor(seconds / MINUTE), "minute");

  const [large, small] = seconds < DAY ? [HOUR, MINUTE] : [DAY, HOUR];
  const larges = formatCount(Math.floor(seconds / large), seconds < DAY ? "hour" : "day");
  const rest = Math.floor((seconds % large) / small);
  return rest === 0 ? larges : `${larges} ${formatCount(rest, seconds < DAY ? "minute" : "hour")}`;
};

/** Writes an interval after "every", such as "30 seconds", "minute" or "5 minutes". */
export const formatInterval = (seconds: number): string => {
  const [size, unit] =
    seconds % HOUR === 0 ? [HOUR, "hour"] : seconds % MINUTE === 0 ? [MINUTE, "minute"] : [1, "second"];
  return seconds === size ? unit : formatCount(seconds / size, unit);
};

/** Writes how long ago something was, such as "5 minutes ago". */
export const formatAgo = (at: string, now: Date = new Date()): string => {
  const seconds = (now.getTime() - new Date(at).getTime()) / 1_000;
  if (seconds < MINUTE) return "just now";
  if (seconds < HOUR) return `${formatCount(Math.floor(seconds / MINUTE), "minute")} ago`;
  if (seconds < DAY) return `${formatCount(Math.floor(seconds / HOUR), "hour")} ago`;
  return `${formatCount(Math.floor(seconds / DAY), "day")} ago`;
};

const MEGABYTE = 1024 ** 2;
const GIGABYTE = 1024 ** 3;

/** Writes a size, such as "212 MB" or "24.1 GB". */
export const formatBytes = (bytes: number): string =>
  bytes < GIGABYTE ? `${Math.round(bytes / MEGABYTE)} MB` : `${(bytes / GIGABYTE).toFixed(1)} GB`;

/** Writes a metric of the device, which can be missing without the rest being. */
export const formatReading = <T>(reading: Reading<T>, format: (value: T) => string): string =>
  "value" in reading ? format(reading.value) : "Not available";

/** Says what a Wi-Fi signal's strength means. */
export const describeSignal = (dBm: number): string => {
  if (dBm >= -60) return "Strong";
  if (dBm >= -70) return "Good";
  if (dBm >= -80) return "Weak";
  return "Very weak";
};
