import { send, toApiError } from "../../../api/client";
import { useStatus } from "../../../api/status";
import type { DevSwitches } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import DateField from "../../../components/DateField";
import Note from "../../../components/Note";
import OpenRow from "../../../components/OpenRow";
import Placeholder from "../../../components/Placeholder";
import SelectRow, { type Choice } from "../../../components/SelectRow";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import WhenLoaded from "../../../components/WhenLoaded";
import { useGate } from "../../../gateActions";
import { notifyError } from "../../../messages";
import { closeSheets } from "../../../router/sheets";
import styles from "../settings.module.css";

const UPDATES: readonly Choice<DevSwitches["update"]>[] = [
  { value: "none", name: "Up to date" },
  { value: "available", name: "Ready" },
  { value: "installing", name: "Installing" },
  { value: "failed", name: "Failed" },
];

// Ordinary, warm enough to be dimmed, and too warm to stay on
const TEMPERATURES: readonly number[] = [48, 76, 85];

const listTemperatures = (present: number): Choice<number>[] =>
  [...new Set([...TEMPERATURES, present])]
    .sort((one, other) => one - other)
    .map((celsius) => ({ value: celsius, name: `${celsius}°C` }));

/** What the preview on a computer stands in for. The real display has no such sheet. */
const Preview = () => {
  const switches = useResource<DevSwitches>("/api/dev");
  const { refresh: refreshStatus } = useStatus();
  const { checkSession } = useGate();

  const change = async (patch: Partial<DevSwitches>) => {
    const undo = switches.change((before) => ({ ...before, ...patch }));
    try {
      await send("PATCH", "/api/dev", patch);
      void refreshStatus();
      return true;
    } catch (error) {
      undo();
      notifyError(toApiError(error));
      return false;
    }
  };

  const startSetup = async () => {
    if (!(await change({ setup: "needed" }))) return;
    closeSheets();
    checkSession();
  };

  return (
    <Sheet title="Preview">
      <div className={styles.words}>
        <Note isSmall>You're looking at a preview. These stand in for what only the real display can do.</Note>
      </div>
      <WhenLoaded
        resource={switches}
        failure="The preview's switches couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={8} />}
        isPart
      >
        {(now) => (
          <>
            <SwitchRow name="Music is playing" isOn={now.music} setIsOn={(music) => void change({ music })} />
            <SwitchRow name="No internet" isOn={now.offline} setIsOn={(offline) => void change({ offline })} />
            <SwitchRow
              name="The clock is not set"
              isOn={!now.clock_synced}
              setIsOn={(isUnset) => void change({ clock_synced: !isUnset })}
            />
            <SwitchRow
              name="The card is full"
              isOn={now.storage_full}
              setIsOn={(isFull) => void change({ storage_full: isFull })}
            />
            <SelectRow
              name="Processor"
              note="It dims when warm, then goes off"
              choices={listTemperatures(now.temperature_c)}
              value={now.temperature_c}
              setValue={(celsius) => void change({ temperature_c: celsius })}
            />
            <SelectRow
              name="Update"
              choices={UPDATES}
              value={now.update}
              setValue={(update) => void change({ update })}
            />
            <DateField
              label="Pretended time"
              hasTime
              date={now.now || null}
              setDate={(time) => void change({ now: time ?? "" })}
            />
            <OpenRow
              name="First-time set-up"
              note={'The Wi-Fi password "wrong" makes joining fail'}
              action={() => void startSetup()}
            />
          </>
        )}
      </WhenLoaded>
    </Sheet>
  );
};

export default Preview;
