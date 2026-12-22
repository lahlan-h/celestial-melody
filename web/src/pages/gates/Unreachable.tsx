import Note from "../../components/Note";
import PrimaryButton from "../../components/PrimaryButton";
import GateFrame from "./GateFrame";
import styles from "./GateFrame.module.css";

interface UnreachableProps {
  /** The display was seen to begin an update or a restart, so its silence is expected. */
  isRestarting: boolean;
  isChecking: boolean;
  retry: () => void;
}

/** Shown while the display does not answer. App keeps asking, and shows the page again when it does. */
const Unreachable = ({ isRestarting, isChecking, retry }: UnreachableProps) =>
  isRestarting ? (
    <GateFrame icon="celestial-melody" title="The display is restarting.">
      <Note>This takes a minute or two. Keep it switched on; this page comes back by itself.</Note>
    </GateFrame>
  ) : (
    <GateFrame icon="celestial-melody" title="Couldn't reach the display.">
      <Note>
        Check the display is switched on and your phone is on the same Wi‑Fi. This page keeps trying by itself.
      </Note>
      <div className={styles.actions}>
        <PrimaryButton text="Try again" busyText="Trying…" isBusy={isChecking} action={retry} />
      </div>
    </GateFrame>
  );

export default Unreachable;
