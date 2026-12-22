import { useState } from "react";

import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { ScheduleEntry } from "../../api/types";
import Button from "../../components/Button";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Row from "../../components/Row";
import Toggle from "../../components/Toggle";
import { findScheduleEntry } from "../../display/describeShowing";
import { readTime } from "../../display/format";
import { LAYOUT_NAMES } from "../../display/options";
import EntryDialog from "./EntryDialog";
import RowButton from "./RowButton";
import { describeOverlap, describeTimes, MAX_ENTRIES, nameShow } from "./schedule";
import SettingsSection, { WithSettings } from "./SettingsSection";

const NEW_ENTRY: ScheduleEntry = { from: "22:30", to: "07:00", show: "off" };

/** When the display shows something other than the chosen layout, or nothing. */
const ScheduleSettings = () => {
  const { change, save } = useSettings();
  const { data: status } = useStatus();
  /** The entry that is open: its place in the list, or "new". */
  const [open, setOpen] = useState<number | "new" | null>(null);

  return (
    <SettingsSection title="Schedule" blurb="Show something else, or switch the display off, at set times.">
      <WithSettings>
        {({ schedule: { enabled, entries }, clock, layout }) => {
          const isTwentyFourHour = clock.twenty_four_hour;
          const inForce =
            enabled && status?.time.synced ? findScheduleEntry(entries, readTime(status.time.now)) : undefined;
          const saveEntries = (next: ScheduleEntry[]) => save({ schedule: { entries: next } });
          const openEntry = open === "new" ? NEW_ENTRY : open === null ? undefined : entries[open];

          return (
            <>
              <Group
                note={
                  enabled
                    ? `Outside these times the display shows ${LAYOUT_NAMES[layout]}, the layout you chose.`
                    : "While this is off, the times below are kept but not used."
                }
              >
                <Row label="Use the schedule">
                  <Toggle
                    label="Use the schedule"
                    isOn={enabled}
                    setIsOn={(isOn) => void change({ schedule: { enabled: isOn } })}
                  />
                </Row>
              </Group>

              <Group
                title="Times"
                note={
                  entries.length > 1 ? "Where two entries overlap, the one higher in the list is used." : undefined
                }
              >
                {entries.length === 0 ? (
                  <EmptyState title="No times yet" text="Add one to switch the display off overnight, for example." />
                ) : (
                  entries.map((entry, index) => (
                    <RowButton
                      // An entry has no name of its own, and two can be the same
                      key={index}
                      label={`${nameShow(entry.show)}${entry === inForce ? " · now" : ""}`}
                      detail={[
                        `${describeTimes(entry, isTwentyFourHour)}.`,
                        describeOverlap(entries, index, isTwentyFourHour),
                      ]
                        .filter(Boolean)
                        .join(" ")}
                      value="Edit"
                      action={() => setOpen(index)}
                    />
                  ))
                )}
              </Group>

              <Button
                text={entries.length < MAX_ENTRIES ? "Add a time" : `${MAX_ENTRIES} is the most it can hold`}
                disabled={entries.length >= MAX_ENTRIES}
                action={() => setOpen("new")}
              />

              {openEntry && (
                <EntryDialog
                  entry={openEntry}
                  isNew={open === "new"}
                  isTwentyFourHour={isTwentyFourHour}
                  onSave={(entry) =>
                    saveEntries(
                      open === "new"
                        ? [...entries, entry]
                        : entries.map((each, index) => (index === open ? entry : each)),
                    )
                  }
                  onRemove={() => saveEntries(entries.filter((_, index) => index !== open))}
                  onClose={() => setOpen(null)}
                />
              )}
            </>
          );
        }}
      </WithSettings>
    </SettingsSection>
  );
};

export default ScheduleSettings;
