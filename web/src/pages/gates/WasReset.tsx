import Note from "../../components/Note";
import GateFrame from "./GateFrame";

/** Shown once the display has forgotten its Wi-Fi, and with it the way this phone reached it. */
const WasReset = () => (
  <GateFrame icon="qr-code" title="The display has been reset.">
    <Note>Scan the QR code on it to set it up again.</Note>
  </GateFrame>
);

export default WasReset;
