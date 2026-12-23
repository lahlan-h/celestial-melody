import { useMemo, useState } from "react";

import type { ForecastEntry, Weather } from "../../api/types";
import Note from "../../components/Note";
import Sentence from "../../components/Sentence";
import TextButton from "../../components/TextButton";
import Word from "../../components/Word";
import { formatTime, readTime } from "../../display/format";
import { openSheet } from "../../router/sheets";
import Credit from "./Credit";
import { describeAhead, describeNow, describeOld } from "./describeWeather";
import { createOutlook, createSunDay, findHour, HOUR_MS, readHeight } from "./outlook";
import SkyAhead from "./SkyAhead";
import { useForecastPreview } from "./useForecastPreview";
import { useLookAhead } from "./useLookAhead";
import Week from "./Week";
import styles from "./Weather.module.css";

/** The time at the place. It is written from the present hour, whose zone is the place's. */
const writeNow = (start: number, hour: string): string => {
  const minutes = Math.min(59, Math.floor((start - Date.parse(hour)) / (HOUR_MS / 60)));
  return `${readTime(hour).slice(0, 3)}${String(minutes).padStart(2, "0")}`;
};

interface ForecastProps {
  /** Has a place, the weather now, and at least the present hour and day. */
  report: Weather;
  isTwentyFourHour: boolean;
}

/** The weather in a sentence, and under it the same sentence as a sky. */
const Forecast = ({ report, isTwentyFourHour }: ForecastProps) => {
  const place = report.place!;
  // Every answer of the display is a new report, so this keeps up with the time
  const { outlook, days, now } = useMemo(() => {
    const { hourly, daily } = report;
    const now = Date.now();
    return {
      now,
      outlook: createOutlook(hourly, now),
      days: daily.map((day) => createSunDay(day, hourly, place.longitude)),
    };
  }, [report, place]);
  const { moment, hasLooked, look, goBack } = useLookAhead(outlook);

  const here = outlook.hours[0]!.time;
  const hour = moment === null ? null : findHour(outlook, moment);
  const describe = () => {
    if (hour) return describeAhead(hour, here, isTwentyFourHour);
    return report.stale ? describeOld(report, isTwentyFourHour, now) : describeNow(report);
  };
  const [openDate, setOpenDate] = useState<string | null>(null);
  // Null also while the sun runs back, when the hours it passes are not what is looked at
  const [lastTouched, setLastTouched] = useState<"sky" | "day" | null>(null);

  const findPreviewed = (): ForecastEntry | null => {
    // The present hour and today are not ahead
    if (lastTouched === "sky") return hour && hour !== outlook.hours[0] ? { hour: hour.time } : null;
    const isAhead = report.daily.findIndex(({ date }) => date === openDate) > 0;
    return lastTouched === "day" && isAhead ? { day: openDate! } : null;
  };
  useForecastPreview(findPreviewed());

  const { opening, closing, note } = describe();

  return (
    <>
      <Sentence lines={3}>
        {opening} in{" "}
        <Word action={() => openSheet("place")} stop=".">
          {place.name}
        </Word>
        {closing && ` ${closing}`}
      </Sentence>
      <div className={styles.note} data-old={report.stale}>
        <Note>{note}</Note>
      </div>
      <SkyAhead
        outlook={outlook}
        days={days}
        moment={moment}
        look={(next) => {
          setLastTouched("sky");
          look(next);
        }}
        condition={(hour ?? report.current!).condition}
        temperatureNow={report.current!.temperature}
        nowText={report.stale ? formatTime(writeNow(outlook.start, here), isTwentyFourHour) : "Now"}
        isTwentyFourHour={isTwentyFourHour}
        isBeckoning={!hasLooked || moment !== null}
        description={`${opening} in ${place.name}. ${closing || note}`}
      />
      <div className={styles.hint} data-line>
        {moment === null ? (
          `Drag the ${readHeight(days, outlook.start) > 0 ? "sun" : "moon"} to look ahead.`
        ) : (
          <TextButton
            text="Back to now"
            action={() => {
              setLastTouched(null);
              goBack();
            }}
          />
        )}
      </div>
      <Week
        days={report.daily}
        isTwentyFourHour={isTwentyFourHour}
        openDate={openDate}
        setOpenDate={(date) => {
          // With the day closed, an hour that was looked at before is what is left
          setLastTouched(date === null ? "sky" : "day");
          setOpenDate(date);
        }}
      />
      <Credit report={report} isTwentyFourHour={isTwentyFourHour} now={now} />
    </>
  );
};

export default Forecast;
