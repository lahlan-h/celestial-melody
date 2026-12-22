import { useState } from "react";
import type { FormEvent } from "react";

import { send, toApiError } from "../../api/client";
import Button from "../../components/Button";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Input from "../../components/Input";
import { notify } from "../../components/Toasts";
import { useGate } from "../../gateActions";
import SettingsSection from "./SettingsSection";

const FORM_ID = "change-pin";
const PIN = /^\d{4}$/;

/** Sets the PIN that guards this page, or changes it. */
const SecuritySettings = () => {
  const { session, checkSession } = useGate();
  const isSet = session.pin_set;
  const [current, setCurrent] = useState("");
  const [chosen, setChosen] = useState("");
  const [repeated, setRepeated] = useState("");
  const [isSaving, setIsSaving] = useState(false);
  const [failure, setFailure] = useState("");

  const isDifferent = repeated.length === 4 && repeated !== chosen;
  const canSubmit = (!isSet || PIN.test(current)) && PIN.test(chosen) && repeated === chosen;

  const submit = async (event: FormEvent) => {
    event.preventDefault();
    if (!canSubmit || isSaving) return;
    setIsSaving(true);
    setFailure("");
    try {
      await send("PUT", "/api/pin", isSet ? { current, new: chosen } : { new: chosen }, { quiet: true });
      setCurrent("");
      setChosen("");
      setRepeated("");
      notify(isSet ? "The PIN was changed" : "The PIN is set");
      checkSession();
    } catch (error) {
      // The new PIN stays, as only the current one can have been wrong
      setFailure(toApiError(error).message);
      setCurrent("");
    } finally {
      setIsSaving(false);
    }
  };

  return (
    <SettingsSection
      title={isSet ? "Change PIN" : "Set a PIN"}
      blurb={
        isSet
          ? "Other phones have to enter the new PIN before they can open this page again."
          : "Anyone on your Wi-Fi can open this page. A PIN keeps it to the people you give it to."
      }
      icon={{ name: "lock", alt: "A padlock" }}
    >
      <form id={FORM_ID} onSubmit={submit}>
        <Group
          title="PIN"
          note={isDifferent ? "The two new PINs are different." : "You'll use this PIN to open settings later."}
        >
          {isSet && (
            <Input type="pin" label="Current" value={current} setValue={setCurrent} placeholder="4 digits" />
          )}
          <Input type="pin" label="New" value={chosen} setValue={setChosen} placeholder="4 digits" />
          <Input type="pin" label="Repeat" value={repeated} setValue={setRepeated} placeholder="The new PIN again" />
        </Group>
      </form>
      {failure && <ErrorText>{failure}</ErrorText>}
      <Button
        text={isSet ? "Change PIN" : "Set PIN"}
        busyText="Saving…"
        form={FORM_ID}
        disabled={!canSubmit}
        isBusy={isSaving}
      />
    </SettingsSection>
  );
};

export default SecuritySettings;
