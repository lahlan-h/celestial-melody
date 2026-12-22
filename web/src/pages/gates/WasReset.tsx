import Note from "../../components/Note";
import GateFrame from "./GateFrame";

/** Shown once the display has forgotten its Wi-Fi, and with it the way this phone reached it. */
const WasReset = () => (
  <GateFrame icon="qr-code" title="The display has been reset.">
    <Note>Scan the QR code on it to set it up again.</Note>
    <Note isSmall>
      If your phone can&apos;t join from the code, wait for the display to show the Wi‑Fi password in letters. Choose the
      Wi‑Fi named above it in your phone&apos;s Wi‑Fi list and type the 16 capitals without spaces.
    </Note>
  </GateFrame>
);

export default WasReset;
