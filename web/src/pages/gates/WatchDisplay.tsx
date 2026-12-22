import Note from "../../components/Note";
import GateFrame from "./GateFrame";
import styles from "./GateFrame.module.css";

/** Shown once the home Wi-Fi's details are sent: from here on the display leads. */
const WatchDisplay = () => (
  <GateFrame icon="qr-code" title="Now watch the display.">
    <Note>It has your details and is joining your Wi‑Fi. This page stops here.</Note>
    <ol className={styles.steps}>
      <li>The setup hotspot switches off.</li>
      {/* Hyphens that do not break, as the line ends right at them on most phones */}
      <li>Your phone goes back to your home Wi‑Fi.</li>
      <li>A new QR code appears on the display. Scan it, or open celestial.local in your browser, to continue.</li>
    </ol>
    <Note isSmall>
      If the display flashes a red dot instead, the Wi‑Fi details didn&apos;t work. Setup will restart shortly; rejoin
      the hotspot and try again.
    </Note>
  </GateFrame>
);

export default WatchDisplay;
