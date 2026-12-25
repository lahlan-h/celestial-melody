import { useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../../api/client";
import Field from "../../../components/Field";
import Note from "../../../components/Note";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import Sheet from "../../../components/Sheet";
import { useGate } from "../../../gateActions";
import { closeSheets } from "../../../router/sheets";
import styles from "../settings.module.css";

/** Takes the PIN away, for somebody who knows it. */
const RemovePin = () => {
  const { checkSession } = useGate();
  const [current, setCurrent] = useState("");
  const [isRemoving, setIsRemoving] = useState(false);
  const [refusal, setRefusal] = useState("");

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (current.length !== 4 || isRemoving) return;
    setIsRemoving(true);
    setRefusal("");
    try {
      await send("DELETE", "/api/pin", { current }, { quiet: true });
      checkSession();
      // The sheet below is a form for the PIN that is gone
      closeSheets();
    } catch (error) {
      setRefusal(toApiError(error).message);
      setCurrent("");
      setIsRemoving(false);
    }
  };

  return (
    <Sheet title="Remove the PIN?" exit="cancel">
      <div className={styles.words}>
        <Note>Anyone on your Wi-Fi will be able to change the display.</Note>
      </div>
      <form onSubmit={(event) => void submit(event)}>
        <Field type="pin" label="Current PIN" value={current} setValue={setCurrent} autoFocus />
        <Problem text={refusal} />
        <PrimaryButton
          text="Remove PIN"
          busyText="Removing…"
          disabled={current.length !== 4}
          isBusy={isRemoving}
        />
      </form>
    </Sheet>
  );
};

export default RemovePin;
