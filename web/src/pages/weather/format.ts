import { formatAgo } from "../../display/format";

/** Writes a temperature without its unit, such as "21°". */
export const formatDegrees = (temperature: number): string => {
  const whole = Math.round(temperature);
  // Rounding -0.4 gives a negative zero, which is no colder than zero
  return `${whole === 0 ? 0 : whole}°`;
};

const COMPASS = ["north", "north-east", "east", "south-east", "south", "south-west", "west", "north-west"];

/** Writes the wind, such as "12 km/h from the west". The direction is in degrees from north. */
export const formatWind = (speed: number, unit: string, direction: number): string =>
  speed === 0 ? "Calm" : `${speed} ${unit} from the ${COMPASS[Math.round(direction / 45) % COMPASS.length]}`;

/** Names one of the coming days. The first is today at the place, whatever day it is at the phone. */
export const nameDay = (date: string, index: number): string => {
  if (index === 0) return "Today";
  if (index === 1) return "Tomorrow";
  // Only the date is known, so it is read and written in the same zone
  return new Intl.DateTimeFormat("en-GB", { weekday: "long", timeZone: "UTC" }).format(new Date(`${date}T00:00:00Z`));
};

/** Says how old the weather is. */
export const describeAge = (fetchedAt: string, now?: Date): string => `Updated ${formatAgo(fetchedAt, now)}`;

/** Says why old weather is still shown, or null while it is recent. */
export const describeStaleness = (
  { stale, fetched_at: fetchedAt, error }: { stale: boolean; fetched_at: string | null; error: string },
  now?: Date,
): { title: string; text: string } | null =>
  stale && fetchedAt !== null
    ? {
        title: `${describeAge(fetchedAt, now)}, so this may be out of date`,
        text: `${error || "The display hasn't been able to get anything newer."} The display keeps trying by itself.`,
      }
    : null;
