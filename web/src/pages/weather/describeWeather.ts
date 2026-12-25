import type { Condition, DailyWeather, HourlyWeather, Weather } from "../../api/types";
import { formatAgo, formatTime, readTime } from "../../display/format";
import { HOUR_MS } from "./outlook";

/** Writes a temperature without its unit, such as "21°". */
export const formatDegrees = (temperature: number): string => {
  const whole = Math.round(temperature);
  // Rounding -0.4 gives a negative zero, which is no colder than zero
  return `${whole === 0 ? 0 : whole}°`;
};

/** A condition as it is said after a temperature: "21° and raining". */
const CONDITION_WORDS: Record<Condition, string> = {
  clear: "clear",
  "partly-cloudy": "partly cloudy",
  cloudy: "cloudy",
  fog: "foggy",
  drizzle: "drizzling",
  rain: "raining",
  "heavy-rain": "raining hard",
  sleet: "sleeting",
  snow: "snowing",
  thunderstorm: "stormy",
};

/** A condition's name, such as "Partly cloudy". */
export const nameCondition = (condition: Condition): string => {
  const words = condition.replaceAll("-", " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
};

/** Names a day of the forecast. Only its date is known, so it is read and written in the same zone. */
export const nameDay = (date: string): string =>
  new Intl.DateTimeFormat("en-GB", { weekday: "long", timeZone: "UTC" }).format(new Date(`${date}T00:00:00Z`));

/** The page's sentence with the place left out of its middle: "<opening> in Melbourne. <closing>". */
export interface Saying {
  opening: string;
  closing: string;
  /** The quieter line below it. */
  note: string;
}

const readDate = (at: string) => at.slice(0, 10);
const readHour = (at: string) => Number(at.slice(11, 13));

const AFTERNOON = 15;
const EVENING = 18;
const MORNING = 6;

const nameFall = (condition: Condition) => (condition === "snow" || condition === "sleet" ? "snow" : "rain");

/** Writes the chance of rain or snow, such as "60% chance of rain". */
export const describeChance = ({ condition, precipitation_chance: chance }: HourlyWeather | DailyWeather): string =>
  chance === 0 ? `No ${nameFall(condition)}` : `${chance}% chance of ${nameFall(condition)}`;

const DRY_CONDITIONS: readonly Condition[] = ["clear", "partly-cloudy", "cloudy", "fog"];

const describeFall = (hours: readonly HourlyWeather[], now: Condition): string => {
  const wettest = hours.reduce((most, hour) => (hour.precipitation_chance > most.precipitation_chance ? hour : most));
  // Rain that nobody forecast is no dry day
  if (wettest.precipitation_chance < 20) return DRY_CONDITIONS.includes(now) ? ", and dry" : "";
  // It is falling already
  if (!DRY_CONDITIONS.includes(now) && nameFall(now) === nameFall(wettest.condition)) return "";
  return `, and ${wettest.precipitation_chance < 50 ? "maybe" : "likely"} ${nameFall(wettest.condition)}`;
};

/** Says how it is now and what is coming: the rest of the day, or from the afternoon on the night. */
export const describeNow = ({ current, hourly, daily, wind_unit: windUnit }: Weather): Saying => {
  const now = current!;
  const here = hourly[0]!.time;
  const isTonight = readHour(here) >= AFTERNOON;
  const ahead = hourly.filter(
    ({ time }) => readDate(time) === readDate(here) || (isTonight && readHour(time) < MORNING),
  );
  // The reading of the moment can already be past what was forecast
  const extreme = isTonight
    ? Math.min(now.temperature, ...ahead.map(({ temperature }) => temperature))
    : Math.max(now.temperature, daily[0]!.high);
  return {
    opening: `${formatDegrees(now.temperature)} and ${CONDITION_WORDS[now.condition]}`,
    closing: `${isTonight ? "Down" : "Up"} to ${formatDegrees(extreme)} ${isTonight ? "overnight" : "today"}${describeFall(ahead, now.condition)}.`,
    note:
      `Feels like ${formatDegrees(now.feels_like)}. Humidity ${now.humidity}%, ` +
      (now.wind_speed === 0 ? "no wind." : `wind ${now.wind_speed}\u00a0${windUnit}.`),
  };
};

/** Names the part of the day an hour is in, seen from the present one: the small hours belong to tonight. */
const nameWhen = (at: string, here: string): string => {
  if (readDate(at) === readDate(here)) return readHour(at) >= EVENING ? "Tonight" : "Today";
  return readHour(at) < MORNING - 1 && readHour(here) >= MORNING - 1 ? "Tonight" : "Tomorrow";
};

/** Says what is forecast for one of the coming hours. */
export const describeAhead = (hour: HourlyWeather, here: string, isTwentyFourHour: boolean): Saying => ({
  opening:
    `${nameWhen(hour.time, here)} at ${formatTime(readTime(hour.time), isTwentyFourHour)}, ` +
    `${formatDegrees(hour.temperature)} and ${CONDITION_WORDS[hour.condition]}`,
  closing: "",
  note: describeChance(hour),
});

const DAY_MS = 24 * HOUR_MS;
/** The age from which the panel shows no weather, as internal/weather has it. */
const TOO_OLD_MS = 12 * HOUR_MS;

/** How many days before the present one it was, by the calendar of the place. */
const countDays = (at: string, here: string) => (Date.parse(readDate(here)) - Date.parse(readDate(at))) / DAY_MS;

/** Says when an old forecast was made. The present hour is the place's. */
const nameForecast = (fetchedAt: string, here: string, isTwentyFourHour: boolean): string => {
  const days = countDays(fetchedAt, here);
  if (days !== 0 && days !== 1) return `${nameDay(readDate(fetchedAt))}'s forecast`;
  const hour = formatTime(`${fetchedAt.slice(11, 13)}:00`, isTwentyFourHour);
  return days === 0 ? `The ${hour} forecast` : `Yesterday's ${hour} forecast`;
};

/** Whether the panel still shows this weather. One from the future was fetched before the display's clock was set. */
export const isShownByDisplay = ({ current, fetched_at: fetchedAt }: Weather, now: number): boolean => {
  if (current === null || fetchedAt === null) return false;
  const age = now - Date.parse(fetchedAt);
  return age >= 0 && age < TOO_OLD_MS;
};

/** Says how it should be now by a forecast that is no longer fresh, and what the display does about it. */
export const describeOld = (report: Weather, isTwentyFourHour: boolean, now: number): Saying => {
  const current = report.current!;
  const fetchedAt = report.fetched_at!;
  return {
    opening:
      `${nameForecast(fetchedAt, report.hourly[0]!.time, isTwentyFourHour)} says ` +
      `${formatDegrees(current.temperature)} and ${CONDITION_WORDS[current.condition]} about now`,
    closing: "",
    note:
      `${report.error || "Nothing newer has come since."} ` +
      (isShownByDisplay(report, now)
        ? "The display shows this forecast for up to 12 hours, and keeps trying."
        : "The display no longer shows this forecast, and keeps trying for a newer one."),
  };
};

/** Says when the forecast came, at the foot of the page. */
export const describeAge = (report: Weather, isTwentyFourHour: boolean, now: number): string => {
  const fetchedAt = report.fetched_at!;
  if (!report.stale) return `Updated ${formatAgo(fetchedAt, new Date(now))}.`;
  // With no hours left it can be weeks old, for which the name of a day says too little
  if (report.hourly[0] === undefined) return `Last updated ${formatAgo(fetchedAt, new Date(now))}.`;
  const time = formatTime(readTime(fetchedAt), isTwentyFourHour);
  const isToday = countDays(fetchedAt, report.hourly[0].time) === 0;
  return `Last updated ${isToday ? "" : `on ${nameDay(readDate(fetchedAt))} `}at ${time}.`;
};
