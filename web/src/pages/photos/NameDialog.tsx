import { useId, useState } from "react";
import type { FormEvent } from "react";

import { toApiError } from "../../api/client";
import Button from "../../components/Button";
import Dialog from "../../components/Dialog";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Input from "../../components/Input";
import styles from "./NameDialog.module.css";

const MAX_NAME_LENGTH = 40;

interface NameDialogProps {
  title: string;
  initialName?: string;
  submitText: string;
  busyText: string;
  /** Saves the name. If it fails the dialog stays open with the reason. */
  onSubmit: (name: string) => Promise<unknown>;
  onClose: () => void;
}

/** Asks for an album's name, for a new one or in place of the old. */
const NameDialog = ({ title, initialName = "", submitText, busyText, onSubmit, onClose }: NameDialogProps) => {
  const formId = useId();
  const [name, setName] = useState(initialName);
  const [isBusy, setIsBusy] = useState(false);
  const [failure, setFailure] = useState("");
  const trimmed = name.trim();

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (trimmed === "" || isBusy) return;
    setIsBusy(true);
    setFailure("");
    try {
      await onSubmit(trimmed);
      onClose();
    } catch (error) {
      setFailure(toApiError(error).message);
      setIsBusy(false);
    }
  };

  return (
    <Dialog title={title} onClose={onClose} isBusy={isBusy}>
      <form id={formId} onSubmit={submit}>
        <Group>
          <Input
            type="text"
            label="Name"
            placeholder="Summer holiday"
            value={name}
            setValue={setName}
            maxLength={MAX_NAME_LENGTH}
            disabled={isBusy}
            autoFocus
          />
        </Group>
      </form>
      {failure && <ErrorText>{failure}</ErrorText>}
      <div className={styles.buttons}>
        <Button tone="plain" text="Cancel" action={onClose} disabled={isBusy} />
        <Button text={submitText} busyText={busyText} form={formId} isBusy={isBusy} disabled={trimmed === ""} />
      </div>
    </Dialog>
  );
};

export default NameDialog;
