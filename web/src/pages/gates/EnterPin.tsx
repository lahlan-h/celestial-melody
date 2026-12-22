import { useEffect, useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../api/client";
import Field from "../../components/Field";
import Note from "../../components/Note";
import PrimaryButton from "../../components/PrimaryButton";
import Problem from "../../components/Problem";
import GateFrame from "./GateFrame";
import styles from "./GateFrame.module.css";

const NO_ANSWER = "Couldn't check your PIN with the display. Try again.";

const describeWait = (seconds: number) => (seconds < 60 ? `${seconds} s` : `${Math.ceil(seconds / 60)} min`);

/** Asks for the settings PIN chosen during setup. */
const EnterPin = ({ onUnlocked }: { onUnlocked: () => void }) => {
  const [pin, setPin] = useState("");
  const [isUnlocking, setIsUnlocking] = useState(false);
  const [rejection, setRejection] = useState("");
  // Too many wrong PINs: how much longer the display takes no more
  const [waitSeconds, setWaitSeconds] = useState(0);
  const isWaiting = waitSeconds > 0;

  useEffect(() => {
    if (!isWaiting) return;
    const countdown = setInterval(() => setWaitSeconds((seconds) => seconds - 1), 1_000);
    return () => {
      clearInterval(countdown);
      setRejection("");
    };
  }, [isWaiting]);

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (pin.length !== 4 || isUnlocking || isWaiting) return;
    setIsUnlocking(true);
    setRejection("");
    try {
      await send("POST", "/api/unlock", { pin }, { quiet: true });
      onUnlocked();
    } catch (error) {
      const { isUnreachable, message, retryAfterSeconds } = toApiError(error);
      setRejection(isUnreachable ? NO_ANSWER : message);
      setWaitSeconds(retryAfterSeconds ?? 0);
      setPin("");
      setIsUnlocking(false);
    }
  };

  return (
    <GateFrame icon="lock" title="Enter the PIN to use the display.">
      <Note>It is the PIN you chose during setup.</Note>
      <form className={styles.actions} onSubmit={submit}>
        <Field type="pin" label="PIN" value={pin} setValue={setPin} disabled={isWaiting} autoFocus />
        <Problem text={rejection} />
        <PrimaryButton
          text={isWaiting ? `Try again in ${describeWait(waitSeconds)}` : "Unlock"}
          busyText="Unlocking…"
          disabled={pin.length !== 4 || isWaiting}
          isBusy={isUnlocking}
        />
      </form>
      <details className={styles.help}>
        <summary>Forgot your PIN?</summary>
        <Note>Set the display up again, standing by it. Your photos, settings and Spotify stay as they are.</Note>
        <ol className={styles.steps}>
          <li>Switch your router off, then unplug the display and plug it back in.</li>
          <li>
            Wait for a QR code to appear on the display. The first comes after about five minutes, for 20 seconds, and
            then again every few minutes.
          </li>
          <li>Scan it to join the display&apos;s own Wi‑Fi. The code then changes: scan the new one too.</li>
          <li>Switch the router back on. When your Wi‑Fi is back, enter its details and a new PIN on your phone.</li>
        </ol>
      </details>
    </GateFrame>
  );
};

export default EnterPin;
