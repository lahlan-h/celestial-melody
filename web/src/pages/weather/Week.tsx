import { toWeatherPicture } from "../../api/display";
import type { DailyWeather } from "../../api/types";
import { formatTime, readTime } from "../../display/format";
import { describeChance, formatDegrees, nameCondition, nameDay } from "./describeWeather";
import styles from "./Weather.module.css";

interface WeekProps {
  days: readonly DailyWeather[];
  isTwentyFourHour: boolean;
  /** The date of the day that says more, or null. */
  openDate: string | null;
  setOpenDate: (date: string | null) => void;
}

/** The coming days, each with a bar from its low to its high on the scale of the whole week. A tap says more. */
const Week = ({ days, isTwentyFourHour, openDate, setOpenDate }: WeekProps) => {
  const coldest = Math.min(...days.map(({ low }) => low));
  const warmest = Math.max(...days.map(({ high }) => high));
  // A week that is as warm as it is cold has bars of no length rather than of no number
  const toPercent = (degrees: number) => (degrees / (warmest - coldest || 1)) * 100;
  const writeTime = (at: string) => formatTime(readTime(at), isTwentyFourHour);

  return (
    <ul aria-label="The coming days">
      {days.map((day, index) => {
        const isOpen = day.date === openDate;
        return (
          <li key={day.date} data-line>
            <button
              type="button"
              className={styles.day}
              aria-expanded={isOpen}
              onClick={() => setOpenDate(isOpen ? null : day.date)}
            >
              <img className={styles.sign} src={toWeatherPicture(day.condition, true)} alt="" />
              <span className={styles.words}>
                <span className={styles.name}>{index === 0 ? "Today" : nameDay(day.date)}</span>
                <span className={styles.condition}>{nameCondition(day.condition)}</span>
              </span>
              <span className={styles.low}>
                <span className="visually-hidden">Low </span>
                {formatDegrees(day.low)}
              </span>
              <span className={styles.scale}>
                <span
                  className={styles.range}
                  style={{ left: `${toPercent(day.low - coldest)}%`, right: `${toPercent(warmest - day.high)}%` }}
                />
              </span>
              <span className={styles.high}>
                <span className="visually-hidden">High </span>
                {formatDegrees(day.high)}
              </span>
            </button>
            {isOpen && (
              <p className={styles.more}>
                Down to {formatDegrees(day.low)}. {describeChance(day)}.
                {day.sunrise && day.sunset && ` Sunrise ${writeTime(day.sunrise)}, sunset ${writeTime(day.sunset)}.`}
              </p>
            )}
          </li>
        );
      })}
    </ul>
  );
};

export default Week;
