import { useState } from "react";
import type { FormEvent } from "react";

import { toApiError } from "../../api/client";
import Field from "../../components/Field";
import PrimaryButton from "../../components/PrimaryButton";
import Problem from "../../components/Problem";

const MAX_NAME_LENGTH = 40;

interface NameFormProps {
  initialName?: string;
  submitText: string;
  busyText: string;
  /** Saves the name and goes on from there. If it fails the form stays with the reason. */
  onSubmit: (name: string) => Promise<unknown>;
}

/** Asks for an album's name, for a new one or in place of the old. */
const NameForm = ({ initialName = "", submitText, busyText, onSubmit }: NameFormProps) => {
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
    } catch (error) {
      setFailure(toApiError(error).message);
      setIsBusy(false);
    }
  };

  return (
    <form onSubmit={submit}>
      <Field type="text" label="Name" value={name} setValue={setName} maxLength={MAX_NAME_LENGTH} disabled={isBusy} />
      <Problem text={failure} />
      <PrimaryButton text={submitText} busyText={busyText} isBusy={isBusy} disabled={trimmed === ""} />
    </form>
  );
};

export default NameForm;
