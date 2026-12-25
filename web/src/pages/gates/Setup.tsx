import { useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../api/client";
import Field from "../../components/Field";
import Note from "../../components/Note";
import PrimaryButton from "../../components/PrimaryButton";
import Problem from "../../components/Problem";
import GateFrame from "./GateFrame";
import styles from "./GateFrame.module.css";

const NOT_SENT =
  "Couldn't send your details to the display. Check your phone is still on the setup hotspot, then try again.";

interface SetupProps {
  /** The details sent before these did not work. */
  hasJoinFailed: boolean;
  onSent: () => void;
}

/** Collects the home Wi-Fi details and a settings PIN, over the display's own hotspot. */
const Setup = ({ hasJoinFailed, onSent }: SetupProps) => {
  const [ssid, setSsid] = useState("");
  const [password, setPassword] = useState("");
  const [pin, setPin] = useState("");
  const [isSending, setIsSending] = useState(false);
  const [failure, setFailure] = useState("");
  const canSubmit = ssid !== "" && password !== "" && /^\d{4}$/.test(pin);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSubmit || isSending) return;
    setIsSending(true);
    setFailure("");
    try {
      await send("POST", "/api/setup/wifi", { ssid, password, pin }, { quiet: true });
      onSent();
    } catch (error) {
      const { isUnreachable, message } = toApiError(error);
      setFailure(isUnreachable ? NOT_SENT : message);
    } finally {
      setIsSending(false);
    }
  };

  return (
    <GateFrame icon="celestial-melody" title="Hello. Let's get the display onto your Wi‑Fi.">
      {hasJoinFailed ? (
        <Problem text="The Wi‑Fi details didn't work. Check the name and password, then try again." />
      ) : (
        <Note>It needs your home Wi‑Fi to reach the internet, and a PIN that keeps the settings yours.</Note>
      )}
      <form className={styles.actions} onSubmit={submit}>
        <Field type="text" label="Home Wi‑Fi name" value={ssid} setValue={setSsid} isExact />
        <Field type="password" label="Home Wi‑Fi password" value={password} setValue={setPassword} />
        <Field type="pin" label="Choose a PIN, four digits" value={pin} setValue={setPin} />
        <Problem text={failure} />
        <PrimaryButton text="Connect" busyText="Connecting…" disabled={!canSubmit} isBusy={isSending} />
      </form>
    </GateFrame>
  );
};

export default Setup;
