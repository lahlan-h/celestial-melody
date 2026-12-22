import { useEffect, useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../api/client";
import Button from "../../components/Button";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import Input from "../../components/Input";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import Screen from "../../components/Screen";

const FORM_ID = "enter-pin";
const NO_ANSWER = "Couldn't check your PIN with the display. Try again.";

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
    <Screen
      footer={
        <Button
          text={isWaiting ? `Try again in ${waitSeconds} s` : "Unlock"}
          busyText="Unlocking…"
          form={FORM_ID}
          disabled={pin.length !== 4 || isWaiting}
          isBusy={isUnlocking}
        />
      }
    >
      <form id={FORM_ID} onSubmit={submit}>
        <Page>
          <LandingIcon name="lock" alt="A padlock" />
          <Heading title="Enter your PIN" blurb="Settings are protected by the PIN you chose during setup." />

          <Group title="PIN">
            <Input type="pin" value={pin} setValue={setPin} placeholder="4 digits" disabled={isWaiting} autoFocus />
          </Group>

          {rejection && <ErrorText>{rejection}</ErrorText>}
        </Page>
      </form>
    </Screen>
  );
};

export default EnterPin;
