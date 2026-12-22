import { useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../api/client";
import Button from "../../components/Button";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import Input from "../../components/Input";
import LandingIcon from "../../components/LandingIcon";
import Notice from "../../components/Notice";
import Page from "../../components/Page";
import Screen from "../../components/Screen";

const FORM_ID = "setup";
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
    <Screen
      footer={
        <Button
          text="Connect"
          busyText="Connecting…"
          form={FORM_ID}
          disabled={!canSubmit}
          isBusy={isSending}
        />
      }
    >
      <form id={FORM_ID} onSubmit={submit}>
        <Page>
          <LandingIcon name="celestial-melody" alt="The Celestial Melody logo" />
          <Heading
            title="Connect to your Wi-Fi"
            blurb="Enter your home Wi-Fi details so the display can connect to the internet."
          />

          {hasJoinFailed && (
            <Notice tone="danger" title="The Wi-Fi details didn't work">
              Check the name and password, then try again.
            </Notice>
          )}

          <Group title="Home Wi-Fi" note="Look for red flashing if details are wrong">
            <Input type="text" label="Network" value={ssid} setValue={setSsid} placeholder="Wi-Fi name" />
            <Input
              type="password"
              label="Password"
              value={password}
              setValue={setPassword}
              placeholder="Required"
            />
          </Group>

          <Group title="Settings PIN" note="You'll use this PIN to open settings later">
            <Input type="pin" label="PIN" value={pin} setValue={setPin} placeholder="4 digits" />
          </Group>

          {failure && <ErrorText>{failure}</ErrorText>}
        </Page>
      </form>
    </Screen>
  );
};

export default Setup;
