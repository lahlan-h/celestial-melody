import { useSettings } from "../../api/settings";
import type { Status } from "../../api/types";
import Button from "../../components/Button";
import Notice from "../../components/Notice";

/** What is wrong with the display or stands in its way, most pressing first. Usually nothing. */
const DisplayNotices = ({ status }: { status: Status }) => {
  const { change } = useSettings();
  const { storage, display, device, network, panel, updater } = status;
  const isUnderVoltage = "value" in device.under_voltage && device.under_voltage.value;
  const phase = updater.status?.phase ?? "idle";

  return (
    <>
      {display.showing === "test" && (
        <Button text="Stop the test pattern" action={() => void change({ test_pattern: "" })} />
      )}
      {phase !== "idle" && phase !== "checking" && (
        <Notice tone="info" title="Installing an update">
          The display restarts by itself when it is ready. Keep it switched on.
        </Notice>
      )}
      {storage.read_only && (
        <Notice tone="danger" title="Nothing can be saved">
          The display can't write to its memory card. It keeps running, but forgets changes and photos when it
          restarts.
        </Notice>
      )}
      {!panel.connected && !panel.simulated && (
        <Notice tone="danger" title="The panel isn't answering">
          The picture above is what it should be showing. Unplug the display, wait ten seconds and plug it in again.
        </Notice>
      )}
      {isUnderVoltage && (
        <Notice tone="warning" title="The power supply is too weak">
          Use the display's own power supply and cable, or it may restart without warning.
        </Notice>
      )}
      {!network.online && (
        <Notice tone="warning" title="The display is offline">
          It can't reach the internet. Photos and the clock carry on; weather and music wait until it is back.
        </Notice>
      )}
    </>
  );
};

export default DisplayNotices;
