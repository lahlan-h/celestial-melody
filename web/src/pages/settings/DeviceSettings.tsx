import { useState } from "react";

import { send } from "../../api/client";
import { useStatus } from "../../api/status";
import Action from "../../components/Action";
import ConfirmDialog from "../../components/ConfirmDialog";
import Group from "../../components/Group";
import ResourceView from "../../components/ResourceView";
import Skeleton from "../../components/Skeleton";
import DeviceDetails from "../../display/DeviceDetails";
import { useGate } from "../../gateActions";
import SettingsSection from "./SettingsSection";

/** The display's own numbers, and the way to give it to somebody else. */
const DeviceSettings = () => {
  const status = useStatus();
  const { deviceWasReset } = useGate();
  const [isAsking, setIsAsking] = useState(false);

  return (
    <SettingsSection title="Device">
      <ResourceView
        resource={status}
        errorTitle="Couldn't load the display's details"
        skeleton={
          <>
            <Group title="Connection">
              <Skeleton rows={4} />
            </Group>
            <Group title="Device">
              <Skeleton rows={5} />
            </Group>
          </>
        }
      >
        {(loaded) => <DeviceDetails status={loaded} />}
      </ResourceView>

      <Group note="Forgets your home Wi-Fi, Spotify and PIN, and starts setup again. Your photos, albums and display settings are kept, and so are the dates of the special days.">
        <Action text="Reset device" isDestructive action={() => setIsAsking(true)} />
      </Group>
      {isAsking && (
        <ConfirmDialog
          title="Reset device?"
          text="Forget your home Wi-Fi, Spotify and PIN? The display will need setting up again."
          confirmText="Reset"
          busyText="Resetting…"
          isDestructive
          onConfirm={async () => {
            await send("POST", "/api/device/reset", {}, { quiet: true });
            deviceWasReset();
          }}
          onClose={() => setIsAsking(false)}
        />
      )}
    </SettingsSection>
  );
};

export default DeviceSettings;
