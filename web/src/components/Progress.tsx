import styles from "./Progress.module.css";

interface ProgressProps {
  /** What is being done, such as "Adding photo 3 of 12". */
  label: string;
  /** From 0 to 1, or null for something that cannot say how far it is. */
  done: number | null;
}

/** How far along something slow is. */
const Progress = ({ label, done }: ProgressProps) => (
  <div className={styles.progress}>
    <div className={styles.words}>
      <span>{label}</span>
      {done !== null && <span className={styles.value}>{Math.round(done * 100)}%</span>}
    </div>
    <div
      className={styles.track}
      role="progressbar"
      aria-label={label}
      aria-valuemin={0}
      aria-valuemax={100}
      aria-valuenow={done === null ? undefined : Math.round(done * 100)}
    >
      <div
        className={done === null ? `${styles.bar} ${styles.unknown}` : styles.bar}
        style={{ width: done === null ? "100%" : `${done * 100}%` }}
      />
    </div>
  </div>
);

export default Progress;
