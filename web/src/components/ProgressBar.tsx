import styles from "./ProgressBar.module.css";

interface ProgressBarProps {
  /** What is being done, for a screen reader: the words beside the bar say it to everyone else. */
  label: string;
  /** From 0 to 1, or null for something that cannot say how far it is. */
  done: number | null;
}

/** How far along something slow is. */
const ProgressBar = ({ label, done }: ProgressBarProps) => (
  <div
    className={styles.track}
    role="progressbar"
    aria-label={label}
    aria-valuemin={0}
    aria-valuemax={100}
    aria-valuenow={done === null ? undefined : Math.round(done * 100)}
  >
    <div
      className={done === null ? `${styles.done} ${styles.unknown}` : styles.done}
      style={{ transform: `scaleX(${done ?? 1})` }}
    />
  </div>
);

export default ProgressBar;
