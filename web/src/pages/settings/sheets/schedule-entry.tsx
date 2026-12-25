import { useState } from "react";
import type { FormEvent } from "react";

import { toApiError } from "../../../api/client";
import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import type { ScheduleEntry } from "../../../api/types";
import Actions from "../../../components/Actions";
import Field from "../../../components/Field";
import FieldPair from "../../../components/FieldPair";
import MoonSlider from "../../../components/MoonSlider";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import SelectField from "../../../components/SelectField";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import { SHOW_CHOICES } from "../../../display/options";
import { notifyError } from "../../../messages";
import type { SheetProps } from "../../../sheets";
import { findEntryProblem } from "../schedule";
import WithSettings from "../WithSettings";

type Suggestion = Omit<ScheduleEntry, "brightness">;

const NIGHT: Suggestion = { from: "22:30", to: "07:00", show: "off" };
const MORNING: Suggestion = { from: "07:00", to: "09:00", show: "weather" };

/** What a new entry starts as. Off overnight is what a schedule is for first, but a second time it would do nothing. */
const suggestEntry = (entries: readonly ScheduleEntry[]): Suggestion =>
  entries.some(({ show }) => show === "off") ? MORNING : NIGHT;

interface EntryFormProps {
  entries: readonly ScheduleEntry[];
  /** The place in the list of the entry to change. No entry is there for a new one. */
  index: number;
  /** The display's brightness now, which a new entry starts at. */
  brightness: number;
}

const EntryForm = ({ entries: latest, index, brightness }: EntryFormProps) => {
  const { save, refresh } = useSettings();
  const leave = useLeaveSheet();
  // As the list was when the form was opened. The index counts in it, and another phone may have changed it since.
  const [entries] = useState(latest);
  const isNew = entries[index] === undefined;
  const [draft, setDraft] = useState(entries[index] ?? { ...suggestEntry(entries), brightness });
  const [underWay, setUnderWay] = useState<"save" | "remove" | null>(null);
  const [problem, setProblem] = useState("");
  const isBusy = underWay !== null;

  const change = (patch: Partial<ScheduleEntry>) => {
    setDraft({ ...draft, ...patch });
    setProblem("");
  };

  const saveEntries = async (action: "save" | "remove", next: ScheduleEntry[]) => {
    setUnderWay(action);
    setProblem("");
    try {
      await save({ schedule: { was: entries, entries: next } });
      leave();
    } catch (error) {
      const refusal = toApiError(error);
      if (refusal.status === 409) {
        // The form is about a list that is gone, and the sheet below shows the one there is
        await refresh();
        leave();
        notifyError(refusal);
        return;
      }
      setProblem(refusal.message);
      setUnderWay(null);
    }
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (isBusy) return;
    const wrong = findEntryProblem(draft);
    if (wrong !== null) setProblem(wrong);
    else void saveEntries("save", isNew ? [...entries, draft] : entries.map((each, at) => (at === index ? draft : each)));
  };

  return (
    <Sheet title={isNew ? "Add a time" : "Change this time"} exit="cancel">
      <form noValidate onSubmit={submit}>
        <FieldPair>
          <Field type="time" label="From" value={draft.from} setValue={(from) => change({ from })} disabled={isBusy} />
          <Field type="time" label="To" value={draft.to} setValue={(to) => change({ to })} disabled={isBusy} />
        </FieldPair>
        <SelectField
          label="The display shows"
          choices={SHOW_CHOICES}
          value={draft.show}
          setValue={(show) => change({ show })}
          disabled={isBusy}
        />
        {draft.show !== "off" && (
          <MoonSlider
            label="Brightness"
            value={draft.brightness}
            setValue={(chosen) => change({ brightness: chosen })}
            disabled={isBusy}
          />
        )}
        <Problem text={problem} />
        <Actions>
          <PrimaryButton text="Save" busyText="Saving…" isBusy={underWay === "save"} disabled={isBusy} />
          {!isNew && (
            <TextButton
              text="Remove"
              busyText="Removing…"
              isBusy={underWay === "remove"}
              disabled={isBusy}
              isDanger
              action={() => void saveEntries("remove", entries.filter((_, at) => at !== index))}
            />
          )}
        </Actions>
      </form>
    </Sheet>
  );
};

/** Adds, changes or removes one time of the schedule. */
const ScheduleEntrySheet = ({ details }: SheetProps) => {
  const display = useStatus().data?.display;
  return (
    <WithSettings rows={3}>
      {({ schedule, brightness }) => (
        <EntryForm
          entries={schedule.entries}
          index={Number(details.index)}
          brightness={display?.brightness ?? brightness}
        />
      )}
    </WithSettings>
  );
};

export default ScheduleEntrySheet;
