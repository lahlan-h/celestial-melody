import { send } from "../../../api/client";
import ConfirmSheet from "../../../components/ConfirmSheet";
import { useGate } from "../../../gateActions";
import { closeSheets } from "../../../router/sheets";

/** Asks before the display is made ready for another home. */
const ResetDisplay = () => {
  const { deviceWasReset } = useGate();

  return (
    <ConfirmSheet
      title="Reset this display?"
      text="It forgets the Wi-Fi, Spotify and the PIN, and starts its set-up again. Your photos, albums and settings are kept, and so are the dates of the special days."
      confirmText="Reset"
      busyText="Resetting…"
      onConfirm={() => send("POST", "/api/device/reset", {}, { quiet: true })}
      onDone={() => {
        closeSheets();
        deviceWasReset();
      }}
    />
  );
};

export default ResetDisplay;
