import { useId, useState } from "react";
import type { FormEvent } from "react";

import { toApiError } from "../../api/client";
import type { ScheduleEntry } from "../../api/types";
import Action from "../../components/Action";
import Button from "../../components/Button";
import ChoiceList from "../../components/ChoiceList";
import Dialog from "../../components/Dialog";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Input from "../../components/Input";
import type { Option } from "../../components/Segmented";
import { LAYOUT_OPTIONS } from "../../display/options";
import styles from "./EntryDialog.module.css";
import { describeTimes, findEntryProblem } from "./schedule";

const SHOW_OPTIONS: readonly Option<ScheduleEntry["show"]>[] = [
  { value: "off", name: "Off", detail: "Dark, even when music starts" },
  ...LAYOUT_OPTIONS.map(({ value, name }) => ({ value, name })),
];

interface EntryDialogProps {
  entry: ScheduleEntry;
  isNew: boolean;
  isTwentyFourHour: boolean;
  /** Both throw the reason when the display refuses. */
  onSave: (entry: ScheduleEntry) => Promise<void>;
  onRemove: () => Promise<void>;
  onClose: () => void;
}

/** Adds, changes or removes one entry of the schedule. */
const EntryDialog = ({ entry, isNew, isTwentyFourHour, onSave, onRemove, onClose }: EntryDialogProps) => {
  const [draft, setDraft] = useState(entry);
  const [underWay, setUnderWay] = useState<"save" | "remove" | null>(null);
  const [failure, setFailure] = useState("");
  const formId = useId();
  const problem = findEntryProblem(draft);
  const isBusy = underWay !== null;

  const act = async (action: "save" | "remove", request: Promise<void>) => {
    setUnderWay(action);
    setFailure("");
    try {
      await request;
      onClose();
    } catch (error) {
      setFailure(toApiError(error).message);
      setUnderWay(null);
    }
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (problem === null && !isBusy) void act("save", onSave(draft));
  };

  return (
    <Dialog title={isNew ? "Add a time" : "Edit this time"} onClose={onClose} isBusy={isBusy}>
      <form id={formId} className={styles.form} onSubmit={submit}>
        <Group note={problem ?? `${describeTimes(draft, isTwentyFourHour)}, every day.`}>
          <Input
            type="time"
            label="From"
            value={draft.from}
            setValue={(from) => setDraft({ ...draft, from })}
            disabled={isBusy}
          />
          <Input
            type="time"
            label="To"
            value={draft.to}
            setValue={(to) => setDraft({ ...draft, to })}
            disabled={isBusy}
          />
        </Group>
        <Group title="Show">
          <ChoiceList
            label="Show"
            options={SHOW_OPTIONS}
            value={draft.show}
            setValue={(show) => setDraft({ ...draft, show })}
          />
        </Group>
        {!isNew && (
          <Group>
            <Action
              text={underWay === "remove" ? "Removing…" : "Remove this time"}
              isDestructive
              disabled={isBusy}
              action={() => void act("remove", onRemove())}
            />
          </Group>
        )}
      </form>
      {failure && <ErrorText>{failure}</ErrorText>}
      <div className={styles.buttons}>
        <Button tone="plain" text="Cancel" action={onClose} disabled={isBusy} />
        <Button
          form={formId}
          text={isNew ? "Add" : "Save"}
          busyText={isNew ? "Adding…" : "Saving…"}
          isBusy={underWay === "save"}
          disabled={problem !== null || isBusy}
        />
      </div>
    </Dialog>
  );
};

export default EntryDialog;
