import { useRef, useState } from "react";
import type { ReactNode } from "react";

import { send, toApiError } from "../../api/client";
import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { DisplayStatus, Piece, Settings } from "../../api/types";
import Action from "../../components/Action";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Input from "../../components/Input";
import Row from "../../components/Row";
import { notify } from "../../components/Toasts";
import Toggle from "../../components/Toggle";
import { formatTime } from "../../display/format";
import { PIECE_NAMES } from "../../display/options";
import SettingsSection, { WithSettings } from "./SettingsSection";

interface DateBoxProps {
  label: string;
  /** What the display keeps, "YYYY-MM-DD" or null. */
  date: string | null;
  /** Today at the display: a date has to have been. */
  latest: string | undefined;
  setDate: (date: string | null) => void;
}

/** One date. It is kept when the box is left, because a date is not whole until its last digit. */
const DateBox = ({ label, date, latest, setDate }: DateBoxProps) => {
  const [draft, setDraft] = useState<string | null>(null);

  const keep = () => {
    if (draft === null) return;
    setDraft(null);
    if (draft !== (date ?? "")) setDate(draft || null);
  };

  return (
    <form
      onSubmit={(event) => {
        event.preventDefault();
        keep();
      }}
    >
      <Input
        type="date"
        label={label}
        latest={latest}
        value={draft ?? date ?? ""}
        setValue={setDraft}
        onLeave={keep}
      />
    </form>
  );
};

interface PieceGroupProps {
  piece: Piece;
  note: string;
  /** Called first, so that a date that was just typed is on the display before its piece is asked for. */
  whenSaved: () => Promise<unknown>;
  children: ReactNode;
}

/** One piece: when it plays, and the way to see it now. */
const PieceGroup = ({ piece, note, whenSaved, children }: PieceGroupProps) => {
  const status = useStatus();
  const [isAsking, setIsAsking] = useState(false);
  const [refusal, setRefusal] = useState("");

  const play = async () => {
    setIsAsking(true);
    setRefusal("");
    try {
      await whenSaved();
      await send<DisplayStatus>("POST", "/api/display/special", { piece });
      notify(`${PIECE_NAMES[piece]} is on the display.`);
      void status.refresh();
    } catch (error) {
      setRefusal(toApiError(error).message);
    } finally {
      setIsAsking(false);
    }
  };

  return (
    <>
      {/* The refusal takes the note's place, so that it is in sight next to what was tapped */}
      <Group title={PIECE_NAMES[piece]} note={refusal ? undefined : note}>
        {children}
        <Action text="Play it now" disabled={isAsking} action={() => void play()} />
      </Group>
      {refusal && <ErrorText>{refusal}</ErrorText>}
    </>
  );
};

/** The days that have a piece of their own, which takes the display over for a few seconds. */
const SpecialDaysSettings = () => {
  const { change } = useSettings();
  const today = useStatus().data?.time.now.slice(0, 10);
  const saving = useRef<Promise<unknown>>(Promise.resolve());
  const whenSaved = () => saving.current;
  const changeDays = (days: Partial<Settings["special_days"]>) => {
    saving.current = change({ special_days: days });
  };

  return (
    <SettingsSection title="Special days" blurb="On a few days a year the display plays something of its own.">
      <WithSettings>
        {({ special_days: days, clock, weather }) => {
          const at = (time: string) => formatTime(time, clock.twenty_four_hour);
          const needsPlace = weather.place ? "" : " It needs a place for the weather, to know the sky above it.";

          return (
            <>
              <PieceGroup
                piece="birthday"
                note={`On the birthday at ${at("08:00")} and ${at("20:00")}: the planets go back to where they were that day.`}
                whenSaved={whenSaved}
              >
                <DateBox
                  label="Birthday"
                  date={days.birthday}
                  latest={today}
                  setDate={(birthday) => changeDays({ birthday })}
                />
              </PieceGroup>

              <PieceGroup
                piece="anniversary"
                note={`Each year on that day at ${at("00:00")}, ${at("08:00")} and ${at("20:00")}: the sky as it was that night.${needsPlace}`}
                whenSaved={whenSaved}
              >
                <DateBox
                  label="Anniversary"
                  date={days.anniversary}
                  latest={today}
                  setDate={(anniversary) => changeDays({ anniversary })}
                />
              </PieceGroup>

              <PieceGroup
                piece="valentines"
                note={`At ${at("08:00")} and ${at("20:00")}.${needsPlace}`}
                whenSaved={whenSaved}
              >
                <Row label="On 14 February">
                  <Toggle
                    label="On 14 February"
                    isOn={days.valentines}
                    setIsOn={(valentines) => changeDays({ valentines })}
                  />
                </Row>
              </PieceGroup>

              <PieceGroup piece="new-year" note="The last ten seconds of the year." whenSaved={whenSaved}>
                <Row label="On 31 December">
                  <Toggle
                    label="On 31 December"
                    isOn={days.new_year}
                    setIsOn={(newYear) => changeDays({ new_year: newYear })}
                  />
                </Row>
              </PieceGroup>
            </>
          );
        }}
      </WithSettings>
    </SettingsSection>
  );
};

export default SpecialDaysSettings;
