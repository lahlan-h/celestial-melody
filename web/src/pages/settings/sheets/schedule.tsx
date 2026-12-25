import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import Note from "../../../components/Note";
import OpenRow from "../../../components/OpenRow";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import TextButton from "../../../components/TextButton";
import { readTime } from "../../../display/format";
import { openSheet } from "../../../router/sheets";
import DayBand from "../DayBand";
import { describeOverlap, describeShow, describeSpan, MAX_ENTRIES } from "../schedule";
import WithSettings from "../WithSettings";

/** When the display shows something other than the chosen layout, or nothing. */
const Schedule = () => {
  const { change } = useSettings();
  const time = useStatus().data?.time;

  return (
    <Sheet title="Schedule">
      <WithSettings rows={3}>
        {({ schedule: { enabled, entries }, clock: { twenty_four_hour: isTwentyFourHour } }) => (
          <>
            <SwitchRow
              name="Follow the schedule"
              note="At other times it shows what you chose"
              isOn={enabled}
              setIsOn={(isOn) => void change({ schedule: { enabled: isOn } })}
            />
            {enabled && (
              <>
                <DayBand
                  entries={entries}
                  now={time?.synced ? readTime(time.now) : undefined}
                  isTwentyFourHour={isTwentyFourHour}
                />
                {entries.length === 0 && (
                  <Note>No times yet. Add one to switch the display off overnight, for example.</Note>
                )}
                {entries.map((entry, index) => (
                  <OpenRow
                    // An entry has no name of its own, and two can be the same
                    key={index}
                    name={describeSpan(entry, isTwentyFourHour)}
                    note={[describeShow(entry), describeOverlap(entries, index, isTwentyFourHour)]
                      .filter(Boolean)
                      .join(". ")}
                    hint="Change"
                    action={() => openSheet("schedule-entry", { index: String(index) })}
                  />
                ))}
                {entries.length > 1 && <Note isSmall>If two times overlap, the first in the list wins.</Note>}
                {entries.length < MAX_ENTRIES ? (
                  <TextButton text="Add a time" action={() => openSheet("schedule-entry")} />
                ) : (
                  <Note isSmall>{MAX_ENTRIES} times are the most it can hold.</Note>
                )}
              </>
            )}
          </>
        )}
      </WithSettings>
    </Sheet>
  );
};

export default Schedule;
