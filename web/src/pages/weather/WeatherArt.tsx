import type { Condition } from "../../api/types";
import styles from "./Weather.module.css";

interface WeatherArtProps {
  condition: Condition;
  isDay: boolean;
  /** Fills the card of the weather now, rather than sitting in a line of the forecast. */
  isLarge?: boolean;
  /** Left out when the words beside it already say it. */
  alt?: string;
}

/** The panel's own picture of a kind of weather, on black as the panel shows it. */
const WeatherArt = ({ condition, isDay, isLarge = false, alt = "" }: WeatherArtProps) => (
  <img
    className={isLarge ? `${styles.art} ${styles.largeArt}` : styles.art}
    src={`/api/art/weather/${condition}-${isDay ? "day" : "night"}.png`}
    alt={alt}
  />
);

/** A condition's name in words, such as "Partly cloudy". */
export const nameCondition = (condition: Condition): string => {
  const words = condition.replaceAll("-", " ");
  return words.charAt(0).toUpperCase() + words.slice(1);
};

export default WeatherArt;
