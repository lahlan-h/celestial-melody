import type { Weather } from "../../api/types";
import Group from "../../components/Group";
import Notice from "../../components/Notice";
import Row from "../../components/Row";
import { formatTime, readTime } from "../../display/format";
import { toHref } from "../../router/router";
import { describeAge, describeStaleness, formatDegrees, formatWind, nameDay } from "./format";
import WeatherArt, { nameCondition } from "./WeatherArt";
import styles from "./Weather.module.css";

interface ForecastProps {
  weather: Weather;
  isTwentyFourHour: boolean;
}

/** The weather at the display's place: now, the coming hours and the coming days. */
const Forecast = ({ weather, isTwentyFourHour }: ForecastProps) => {
  const { current, hourly, daily, fetched_at: fetchedAt, error } = weather;
  const staleness = describeStaleness(weather);
  const writeTime = (at: string) => formatTime(readTime(at), isTwentyFourHour);
  const today = daily[0];

  return (
    <>
      {staleness && (
        <Notice tone="warning" title={staleness.title}>
          {staleness.text}
        </Notice>
      )}

      {current && (
        <Group title="Now">
          <div className={styles.now}>
            <WeatherArt condition={current.condition} isDay={current.is_day} isLarge />
            <div>
              <p className={styles.temperature}>
                {formatDegrees(current.temperature)}
                <span className={styles.unit}>{weather.temperature_unit.replace("°", "")}</span>
              </p>
              <p className={styles.description}>{current.description}</p>
              {today && (
                <p className={`${styles.muted} ${styles.extremes}`}>
                  <span>High {formatDegrees(today.high)}</span>
                  <span>Low {formatDegrees(today.low)}</span>
                </p>
              )}
            </div>
          </div>
          <Row label="Feels like" value={formatDegrees(current.feels_like)} />
          <Row label="Humidity" value={`${current.humidity}%`} />
          <Row label="Wind" value={formatWind(current.wind_speed, weather.wind_unit, current.wind_direction)} />
        </Group>
      )}

      {hourly.length > 0 && (
        <Group title="Next 24 hours" note="The percentage is the chance of rain or snow.">
          {/* It scrolls sideways, which a keyboard can only do with the list in focus */}
          <ul className={styles.hours} tabIndex={0} aria-label="Next 24 hours">
            {hourly.map((hour, index) => (
              <li key={hour.time} className={styles.hour}>
                <span className={styles.time}>{index === 0 ? "Now" : writeTime(hour.time)}</span>
                <WeatherArt condition={hour.condition} isDay={hour.is_day} alt={nameCondition(hour.condition)} />
                <span className={styles.degrees}>{formatDegrees(hour.temperature)}</span>
                <span className={styles.muted}>{hour.precipitation_chance}%</span>
              </li>
            ))}
          </ul>
        </Group>
      )}

      {daily.length > 0 && (
        <Group title="Coming days">
          {daily.map((day, index) => (
            <div key={day.date} className={styles.day}>
              <div>
                <p>{nameDay(day.date, index)}</p>
                <p className={styles.muted}>
                  {nameCondition(day.condition)}, {day.precipitation_chance}%
                </p>
              </div>
              <WeatherArt condition={day.condition} isDay />
              <span className={styles.range}>
                <span className="visually-hidden">High </span>
                <span className={styles.degrees}>{formatDegrees(day.high)}</span>
                <span className="visually-hidden"> low</span>
                <span className={styles.low}> {formatDegrees(day.low)}</span>
              </span>
              {day.sunrise && day.sunset && (
                <p className={`${styles.muted} ${styles.sun}`}>
                  Sunrise {writeTime(day.sunrise)} · Sunset {writeTime(day.sunset)}
                </p>
              )}
            </div>
          ))}
        </Group>
      )}

      <Group>
        <Row label="Place and units" href={toHref("settings", "weather")} />
      </Group>

      <p className={styles.footer}>
        {fetchedAt && !staleness && `${describeAge(fetchedAt)}. `}
        {error && !staleness && `${error} `}
        <a href="https://open-meteo.com/" target="_blank" rel="noreferrer">
          Weather data by Open-Meteo.com
        </a>
      </p>
    </>
  );
};

export default Forecast;
