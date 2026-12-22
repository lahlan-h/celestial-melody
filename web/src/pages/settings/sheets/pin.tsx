import { useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../../api/client";
import Field from "../../../components/Field";
import Note from "../../../components/Note";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import ThemedIcon from "../../../components/ThemedIcon";
import { useGate } from "../../../gateActions";
import { notify } from "../../../messages";
import { openSheet } from "../../../router/sheets";
import styles from "../settings.module.css";

const PIN = /^\d{4}$/;

/** Sets the PIN that guards this page, or changes it. */
const PinSheet = () => {
  const { session, checkSession } = useGate();
  const leave = useLeaveSheet();
  // As it was when the sheet was opened, so that a first PIN does not turn it into another form as it slides away
  const [isSet] = useState(session.pin_set);
  const [current, setCurrent] = useState("");
  const [chosen, setChosen] = useState("");
  const [repeated, setRepeated] = useState("");
  const [isSaving, setIsSaving] = useState(false);
  const [refusal, setRefusal] = useState("");

  const isDifferent = repeated.length === 4 && repeated !== chosen;
  const canSubmit = (!isSet || PIN.test(current)) && PIN.test(chosen) && repeated === chosen;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSubmit || isSaving) return;
    setIsSaving(true);
    setRefusal("");
    try {
      await send("PUT", "/api/pin", isSet ? { current, new: chosen } : { new: chosen }, { quiet: true });
      checkSession();
      leave();
      notify("PIN saved");
    } catch (error) {
      // The new PIN stays, as only the current one can have been wrong
      setRefusal(toApiError(error).message);
      setCurrent("");
      setIsSaving(false);
    }
  };

  return (
    <Sheet title="PIN">
      <div className={styles.icon}>
        <ThemedIcon name="lock" size={64} />
      </div>
      <div className={styles.words}>
        <Note>Phones ask for this once before they can change the display.</Note>
      </div>
      <form onSubmit={(event) => void submit(event)}>
        {isSet && <Field type="pin" label="Current PIN" value={current} setValue={setCurrent} />}
        <Field
          type="pin"
          label={isSet ? "New PIN" : "New PIN, four digits"}
          value={chosen}
          setValue={setChosen}
        />
        <Field type="pin" label="New PIN again" value={repeated} setValue={setRepeated} />
        <Problem text={isDifferent ? "The two new PINs are different." : refusal} />
        <PrimaryButton
          text={isSet ? "Change PIN" : "Set a PIN"}
          busyText="Saving…"
          disabled={!canSubmit}
          isBusy={isSaving}
        />
      </form>
      {isSet && <TextButton text="Remove PIN" isDanger action={() => openSheet("remove-pin")} />}
    </Sheet>
  );
};

export default PinSheet;
