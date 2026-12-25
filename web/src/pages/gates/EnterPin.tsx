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
  // Too many wrong PINs: the display takes no more until then. The clock tells, because a phone that sleeps counts no
  // seconds.
  const [waitsUntil, setWaitsUntil] = useState(0);
  const [now, setNow] = useState(0);
  const waitSeconds = Math.max(0, Math.ceil((waitsUntil - now) / 1_000));
  const isWaiting = waitSeconds > 0;

  useEffect(() => {
    if (!isWaiting) return;
    const countdown = setInterval(() => setNow(Date.now()), 1_000);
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
      setNow(Date.now());
      setWaitsUntil(Date.now() + (retryAfterSeconds ?? 0) * 1_000);
      setPin("");
      setIsUnlocking(false);
    }
  };

  return (
    <GateFrame icon="lock" title="Enter the PIN to use the display.">
      <Note>It is the four digits chosen during setup, or since then in Settings.</Note>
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
          <li>Take screenshots of all these steps. This page goes away with your Wi‑Fi.</li>
          <li>Switch your router off, then unplug the display and plug it back in.</li>
          <li>
            Wait about five minutes. The display shows a QR code for 20 seconds, then a Wi‑Fi password in letters for 45
            seconds, and both again about every six minutes. If the display was switched off, it stops after half an hour
            and stays dark: unplug it and plug it back in to see them again.
          </li>
          <li>
            Scan the code to join the display&apos;s own Wi‑Fi. If your phone can&apos;t, take a photo of the password, choose
            the Wi‑Fi named above it in your phone&apos;s Wi‑Fi list and type the 16 capitals without spaces.
          </li>
          <li>The display then shows a new code. Scan it too, or open 10.42.0.1 in your browser.</li>
          <li>
            Switch the router back on. Until your Wi‑Fi is back, keep your phone awake with the setup page open, or the
            display goes back to your Wi‑Fi with the old PIN. Then enter your Wi‑Fi&apos;s details and a new PIN. If the
            page stops answering first, begin again at step 2.
          </li>
        </ol>
      </details>
    </GateFrame>
  );
};

export default EnterPin;
