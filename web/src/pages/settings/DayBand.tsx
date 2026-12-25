import type { ScheduleEntry } from "../../api/types";
import styles from "./DayBand.module.css";
import { layOutDay, MINUTES_A_DAY, nameShow, toMinute } from "./schedule";

// Any narrower and the name of what is shown and its brightness would not fit on it
const SHORTEST_NAMED_MINUTES = 200;

const HOURS = ["12\u00a0am", "6", "noon", "6", "12\u00a0am"];
const TWENTY_FOUR_HOURS = ["0", "6", "12", "18", "24"];

const toShare = (minutes: number) => `${((minutes / MINUTES_A_DAY) * 100).toFixed(2)}%`;

interface DayBandProps {
  entries: readonly ScheduleEntry[];
  /** The display's time, "HH:MM", or undefined while it is not known. */
  now: string | undefined;
  isTwentyFourHour: boolean;
}

/** The schedule as one day from midnight to midnight. The list under it says the same in words. */
const DayBand = ({ entries, now, isTwentyFourHour }: DayBandProps) => (
  <div aria-hidden="true">
    <div className={styles.band}>
      {layOutDay(entries).map(({ from, to, show, brightness }, index) => (
        <span
          key={index}
          className={show === "off" ? styles.off : styles.lit}
          style={{ left: toShare(from), width: toShare(to - from) }}
        >
          {to - from > SHORTEST_NAMED_MINUTES && (
            <>
              {nameShow(show)}
              {show !== "off" && <span className={styles.brightness}>{brightness}%</span>}
            </>
          )}
        </span>
      ))}
      {now && <span className={styles.now} style={{ left: toShare(toMinute(now)) }} />}
    </div>
    <div className={styles.hours}>
      {(isTwentyFourHour ? TWENTY_FOUR_HOURS : HOURS).map((hour, index) => (
        <span key={index}>{hour}</span>
      ))}
    </div>
  </div>
);

export default DayBand;
