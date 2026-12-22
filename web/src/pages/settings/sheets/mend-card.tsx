import Note from "../../../components/Note";
import Sheet from "../../../components/Sheet";
import styles from "../settings.module.css";

/** The updater's own page, which works without a card and is the one place that can erase it. */
const RECOVERY_URL = `http://${window.location.hostname}:8081/`;

/** What to do about a memory card that keeps nothing: first what loses nothing. */
const MendCard = () => (
  <Sheet title="The memory card">
    <p className={styles.statement}>
      <strong>Unplug the display, wait ten seconds and plug it in again.</strong> It repairs its memory card as it
      starts, and that loses nothing.
    </p>
    <p className={styles.statement}>
      If it still can&apos;t use the card, open the{" "}
      <a href={RECOVERY_URL} target="_blank" rel="noreferrer">
        recovery page
      </a>{" "}
      and choose Erase storage. The button is there only when nothing else helps.
    </p>
    <Note>
      Erasing deletes your photos, albums and settings, the PIN and the link to Spotify, for good. The display stays on
      your Wi-Fi and goes back to the version it was made with.
    </Note>
  </Sheet>
);

export default MendCard;
