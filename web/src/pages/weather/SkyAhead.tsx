import { useLayoutEffect, useRef, useState } from "react";
import type { PointerEvent } from "react";

import { toWeatherPicture, toWidgetPicture } from "../../api/display";
import type { Condition } from "../../api/types";
import { formatTime, readTime } from "../../display/format";
import { formatDegrees } from "./describeWeather";
import { drawSky, fromAcross, placeMarker, toAcross } from "./drawSky";
import { findHour, readHeight, toMoment, toShare, type Outlook, type SunDay } from "./outlook";
import styles from "./Weather.module.css";

/** The hours written under the sky are this far apart. */
const HOURS_BETWEEN_MARKS = 4;
/** "16:14" leaves room for the mark after it, and "4:14 pm" does not. */
const LONGEST_BESIDE_ANOTHER = 5;

/** How far a finger goes, in pixels, before it is clear that it goes along the path. */
const SETS_OFF_AFTER = 4;

interface SkyAheadProps {
  outlook: Outlook;
  days: readonly SunDay[];
  /** The moment looked at, or null for now. */
  moment: number | null;
  look: (moment: number | null) => void;
  /** At the moment looked at. */
  condition: Condition;
  temperatureNow: number;
  /** What stands under the first mark: "Now", or the time while the forecast is old. */
  nowText: string;
  isTwentyFourHour: boolean;
  isBeckoning: boolean;
  /** The page's sentence, for a screen reader on the slider. */
  description: string;
}

/** The sky at the place, with the sun or the moon on its path. Drawing it along looks ahead through the hours. */
const SkyAhead = ({
  outlook,
  days,
  moment,
  look,
  condition,
  temperatureNow,
  nowText,
  isTwentyFourHour,
  isBeckoning,
  description,
}: SkyAheadProps) => {
  const sky = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  /** Where a finger went down, and whether it has set off along the path. */
  const finger = useRef<{ x: number; y: number; isDrawing: boolean } | null>(null);
  const [{ width, height }, setSize] = useState({ width: 0, height: 0 });

  useLayoutEffect(() => {
    const element = sky.current!;
    const measure = () => setSize({ width: element.clientWidth, height: element.clientHeight });
    measure();
    const resizing = new ResizeObserver(measure);
    resizing.observe(element);
    return () => resizing.disconnect();
  }, []);

  const shown = moment ?? outlook.start;
  useLayoutEffect(() => {
    if (width > 0) drawSky(canvas.current!, width, height, { outlook, days, moment: shown, condition, isBeckoning });
  }, [width, height, outlook, days, shown, condition, isBeckoning]);

  const { x, y } = placeMarker({ outlook, days }, shown, width, height);
  const isDay = readHeight(days, shown) > 0;
  // On a clear night the moon is what is to be seen. The panel draws it as it is tonight.
  const isMoon = !isDay && condition === "clear";
  const { hours } = outlook;

  const follow = (event: PointerEvent) => {
    const { left } = sky.current!.getBoundingClientRect();
    look(toMoment(outlook, fromAcross((event.clientX - left) / width)));
  };

  const drawAlong = (event: PointerEvent) => {
    if (finger.current === null) return;
    const across = Math.abs(event.clientX - finger.current.x);
    // A finger that goes up or down is scrolling the page, and leaves the sun alone
    finger.current.isDrawing ||= across > SETS_OFF_AFTER && across > Math.abs(event.clientY - finger.current.y);
    if (finger.current.isDrawing) follow(event);
  };

  return (
    <div
      ref={sky}
      className={styles.sky}
      data-line
      onPointerDown={(event) => {
        event.currentTarget.setPointerCapture(event.pointerId);
        finger.current = { x: event.clientX, y: event.clientY, isDrawing: false };
      }}
      onPointerMove={drawAlong}
      // A tap on the sky takes the sun there too
      onPointerUp={(event) => {
        if (finger.current) follow(event);
        finger.current = null;
      }}
      onPointerCancel={() => {
        finger.current = null;
      }}
    >
      <canvas ref={canvas} className={styles.painting} aria-hidden="true" />
      <div className={styles.marker} style={{ transform: `translate(${Math.round(x)}px, ${Math.round(y)}px)` }}>
        <img src={toWeatherPicture(condition, isDay)} alt="" draggable={false} hidden={isMoon} />
        {/* Always there, so that it does not come late when the sun has set */}
        <img src={toWidgetPicture("moon", hours[0]!.time.slice(0, 10))} alt="" draggable={false} hidden={!isMoon} />
      </div>
      <input
        className={styles.slider}
        type="range"
        min={0}
        max={hours.length - 1}
        value={moment === null ? 0 : hours.indexOf(findHour(outlook, moment))}
        aria-label="Look ahead through the next day"
        aria-valuetext={description}
        onChange={(event) => {
          const hour = Number(event.target.value);
          look(hour === 0 ? null : Date.parse(hours[hour]!.time));
        }}
      />
      <div className={styles.marks} aria-hidden="true">
        {hours.map(
          (hour, index) =>
            index % HOURS_BETWEEN_MARKS === 0 && (
              <span
                key={index}
                className={styles.mark}
                hidden={index === HOURS_BETWEEN_MARKS && nowText.length > LONGEST_BESIDE_ANOTHER}
                style={{ left: `${toAcross(index === 0 ? 0 : toShare(outlook, Date.parse(hour.time))) * 100}%` }}
              >
                <span className={styles.degrees}>{formatDegrees(index === 0 ? temperatureNow : hour.temperature)}</span>
                {index === 0 ? nowText : formatTime(readTime(hour.time), isTwentyFourHour)}
              </span>
            ),
        )}
      </div>
    </div>
  );
};

export default SkyAhead;
