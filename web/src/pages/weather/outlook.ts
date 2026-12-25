import type { DailyWeather, HourlyWeather } from "../../api/types";
import { clamp } from "../../clamp";

export const HOUR_MS = 3_600_000;
const HALF_DAY_MS = 12 * HOUR_MS;

/** What can be looked ahead through: from now to the last hour that is known. Its times are in milliseconds. */
export interface Outlook {
  hours: readonly HourlyWeather[];
  start: number;
  end: number;
}

/** The display gives the hours from the present one on. */
export const createOutlook = (hours: readonly HourlyWeather[], now: number): Outlook => {
  const first = Date.parse(hours[0]!.time);
  // A phone and a display that disagree about the time agree again here
  const start = clamp(now, first, first + HOUR_MS);
  // Never without a length, even when the forecast has only its last hour left
  return { hours, start, end: Math.max(Date.parse(hours.at(-1)!.time), start + HOUR_MS) };
};

/** How far along the look ahead a moment is, from 0 for now to 1 for its end. */
export const toShare = ({ start, end }: Outlook, moment: number): number => (moment - start) / (end - start);

/** The moment at a share of the way, or null for now, which is easy to come back to. */
export const toMoment = ({ start, end }: Outlook, share: number): number | null => {
  const moment = start + clamp(share) * (end - start);
  return moment - start < HOUR_MS / 2 ? null : moment;
};

/** The hour that is nearest to a moment. Of two as near it is the later one. */
export const findHour = ({ hours }: Outlook, moment: number): HourlyWeather => {
  const distance = (hour: HourlyWeather) => Math.abs(Date.parse(hour.time) - moment);
  return hours.reduce((nearest, hour) => (distance(hour) <= distance(nearest) ? hour : nearest));
};

/** One day of the sun. */
export interface SunDay {
  /** When it stands highest, in milliseconds. */
  noon: number;
  /** The cosine of how far round from noon it rises and sets: -1 when it is up all day, 1 when it never is. */
  horizon: number;
}

export const createSunDay = (day: DailyWeather, hours: readonly HourlyWeather[], longitude: number): SunDay => {
  if (day.sunrise !== null && day.sunset !== null) {
    const rise = Date.parse(day.sunrise);
    const set = Date.parse(day.sunset);
    return { noon: (rise + set) / 2, horizon: Math.cos(((set - rise) / 2 / HALF_DAY_MS) * Math.PI) };
  }
  // Near the poles it can stay up or down all day. Noon is then known from the place alone.
  const isLight = hours.some(({ time, is_day }) => is_day && time.startsWith(day.date));
  return { noon: Date.parse(`${day.date}T12:00:00Z`) - (longitude / 15) * HOUR_MS, horizon: isLight ? -1 : 1 };
};

/** How high the sun stands: above 0 by day, below it at night, and never further from it than readReach says. */
export const readHeight = (days: readonly SunDay[], moment: number): number => {
  const distance = ({ noon }: SunDay) => Math.abs(noon - moment);
  const { noon, horizon } = days.reduce((nearest, day) => (distance(day) < distance(nearest) ? day : nearest));
  return Math.cos(((moment - noon) / HALF_DAY_MS) * Math.PI) - horizon;
};

export const readReach = (days: readonly SunDay[]): number =>
  1 + Math.max(...days.map(({ horizon }) => Math.abs(horizon)));
