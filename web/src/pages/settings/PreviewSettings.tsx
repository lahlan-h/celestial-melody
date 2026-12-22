import { send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { DevSwitches } from "../../api/types";
import { useResource } from "../../api/useResource";
import Action from "../../components/Action";
import ChoiceList from "../../components/ChoiceList";
import Group from "../../components/Group";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import type { Option } from "../../components/Segmented";
import Skeleton from "../../components/Skeleton";
import Slider from "../../components/Slider";
import { notifyError } from "../../components/Toasts";
import Toggle from "../../components/Toggle";
import { useGate } from "../../gateActions";
import SettingsSection from "./SettingsSection";

const UPDATES: readonly Option<DevSwitches["update"]>[] = [
  { value: "none", name: "Up to date" },
  { value: "available", name: "Available" },
  { value: "installing", name: "Installing" },
  { value: "failed", name: "Failed" },
];

/** The switches of the preview on a computer. */
const PreviewSettings = () => {
  const switches = useResource<DevSwitches>("/api/dev");
  const { refresh: refreshStatus } = useStatus();
  const { checkSession } = useGate();

  const change = async (patch: Partial<DevSwitches>) => {
    const undo = switches.change((before) => ({ ...before, ...patch }));
    try {
      await send("PATCH", "/api/dev", patch);
      void refreshStatus();
    } catch (error) {
      undo();
      notifyError(toApiError(error));
    }
  };

  const startSetup = async () => {
    await change({ setup: "needed" });
    checkSession();
  };

  return (
    <SettingsSection
      title="Preview"
      blurb="You're looking at a preview on a computer. These stand in for what only the device can do."
    >
      <ResourceView
        resource={switches}
        errorTitle="Couldn't load the preview's switches"
        skeleton={
          <Group>
            <Skeleton rows={6} />
          </Group>
        }
      >
        {(now) => (
          <>
            <Group>
              <Row label="Music" detail="Plays a made-up track">
                <Toggle label="Music" isOn={now.music} setIsOn={(music) => void change({ music })} />
              </Row>
              <Row label="No internet" detail="Weather and Spotify stop answering">
                <Toggle label="No internet" isOn={now.offline} setIsOn={(offline) => void change({ offline })} />
              </Row>
              <Row label="Clock set" detail="Off shows dashes for the time">
                <Toggle
                  label="Clock set"
                  isOn={now.clock_synced}
                  setIsOn={(isSet) => void change({ clock_synced: isSet })}
                />
              </Row>
              <Row label="Memory card full" detail="Changes can't be saved">
                <Toggle
                  label="Memory card full"
                  isOn={now.storage_full}
                  setIsOn={(isFull) => void change({ storage_full: isFull })}
                />
              </Row>
              <Slider
                label="Processor temperature"
                min={30}
                max={95}
                value={now.temperature_c}
                setValue={(celsius) => void change({ temperature_c: celsius })}
                format={(celsius) => `${celsius} °C`}
              />
            </Group>
            <Group title="Update">
              <ChoiceList
                label="Update"
                options={UPDATES}
                value={now.update}
                setValue={(update) => void change({ update })}
              />
            </Group>
            <Group note='Shows the hotspot QR code and the Setup page. The password "wrong" makes joining fail.'>
              <Action text="Start first-time setup" action={() => void startSetup()} />
            </Group>
          </>
        )}
      </ResourceView>
    </SettingsSection>
  );
};

export default PreviewSettings;
