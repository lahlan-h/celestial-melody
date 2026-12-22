import { useEffect, useRef, useState } from "react";

import { toApiError } from "../../../api/client";
import { useDisplayActions } from "../../../api/display";
import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import type { Piece, Place, Settings, SpecialDaysReport } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import DateField from "../../../components/DateField";
import Note from "../../../components/Note";
import Problem from "../../../components/Problem";
import RowGroup from "../../../components/RowGroup";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import { PIECE_NAMES } from "../../../display/options";
import { findScheduleEntry } from "../../../display/showing";
import { navigate } from "../../../router/router";
import settingsStyles from "../settings.module.css";
import WithSettings from "../WithSettings";
import styles from "./special-days.module.css";

const PIECES = Object.keys(PIECE_NAMES) as Piece[];

interface PlayOneNowProps {
  days: Settings["special_days"];
  /** Resolves once a date that was just typed is on the display: its piece needs it. */
  whenSaved: () => Promise<unknown>;
}

/** Plays a piece whatever day it is, and goes to Home to see it. */
const PlayOneNow = ({ days, whenSaved }: PlayOneNowProps) => {
  const { playPiece } = useDisplayActions();
  const [isAsking, setIsAsking] = useState(false);
  const [refusal, setRefusal] = useState("");
  const isWithoutDate = (piece: Piece) => (piece === "birthday" || piece === "anniversary") && days[piece] === null;

  const play = async (piece: Piece) => {
    setIsAsking(true);
    setRefusal("");
    try {
      await whenSaved();
      await playPiece(piece);
      navigate("home");
    } catch (error) {
      setRefusal(toApiError(error).message);
    } finally {
      setIsAsking(false);
    }
  };

  return (
    <RowGroup title="Play one now">
      <div className={styles.pieces}>
        {PIECES.map((piece) => (
          <button
            key={piece}
            type="button"
            className={styles.piece}
            aria-label={`Play ${PIECE_NAMES[piece]} now`}
            disabled={isAsking || isWithoutDate(piece)}
            onClick={() => void play(piece)}
          >
            <svg className={styles.mark} viewBox="0 0 24 24" aria-hidden="true">
              <path d="M6 4l14 8-14 8z" />
            </svg>
            {PIECE_NAMES[piece]}
          </button>
        ))}
      </div>
      <Problem text={refusal} />
    </RowGroup>
  );
};

/** Why a day that the owner keeps will have no piece, or nothing. */
const Obstacle = ({ text }: { text: string | undefined }) =>
  text ? (
    <div className={styles.obstacle}>
      <Note isSmall isWarning>
        {text}
      </Note>
    </div>
  ) : null;

/** Says that a piece won't play. The display's own reason speaks of the place as "there". */
const describeRefusal = (reason: string | undefined, place: Place | null) =>
  reason && `This won't play${place ? ` in ${place.name}` : ""}. ${reason}`;

/** What the schedule does to the end of the year, which begins before midnight and goes on after it. */
const describeNewYearObstacle = ({ enabled, entries }: Settings["schedule"]): string | undefined => {
  const isOffAt = (time: string) => enabled && findScheduleEntry(entries, time)?.show === "off";
  if (isOffAt("23:59")) return "The schedule has the display off at midnight, so this won't play.";
  if (isOffAt("00:00")) return "The schedule switches the display off at midnight, before the new year shows.";
  return undefined;
};

/** The days that have a piece of their own, which takes the display over for a few seconds. */
const SpecialDays = () => {
  const { change, answered } = useSettings();
  const { data: report, refresh: refreshReport } = useResource<SpecialDaysReport>("/api/special-days");
  // Whether a piece can be played hangs on its date and on the sky over the place
  const asked = JSON.stringify([answered?.special_days, answered?.weather.place]);
  useEffect(() => void refreshReport(), [asked, refreshReport]);
  // A date has to have been, by the display's own calendar
  const today = useStatus().data?.time.now.slice(0, 10);
  const saving = useRef<Promise<unknown>>(Promise.resolve());
  const changeDays = (days: Partial<Settings["special_days"]>) => {
    saving.current = change({ special_days: days });
  };

  return (
    <Sheet title="Special days">
      <div className={settingsStyles.words}>
        <Note>On these days the display plays a short surprise.</Note>
      </div>
      <WithSettings rows={5}>
        {({ special_days: days, schedule, weather: { place } }) => (
          <>
            <DateField
              label="Birthday"
              date={days.birthday}
              latest={today}
              setDate={(birthday) => changeDays({ birthday })}
            />
            <DateField
              label="Anniversary"
              date={days.anniversary}
              latest={today}
              setDate={(anniversary) => changeDays({ anniversary })}
            />
            <Obstacle text={describeRefusal(report?.refusals.anniversary, place)} />
            <SwitchRow
              name={PIECE_NAMES.valentines}
              note="On 14 February"
              isOn={days.valentines}
              setIsOn={(valentines) => changeDays({ valentines })}
            />
            <Obstacle text={describeRefusal(report?.refusals.valentines, place)} />
            <SwitchRow
              name={PIECE_NAMES["new-year"]}
              note="The last ten seconds of the year"
              isOn={days.new_year}
              setIsOn={(newYear) => changeDays({ new_year: newYear })}
            />
            {days.new_year && <Obstacle text={describeNewYearObstacle(schedule)} />}
            <PlayOneNow days={days} whenSaved={() => saving.current} />
          </>
        )}
      </WithSettings>
    </Sheet>
  );
};

export default SpecialDays;
