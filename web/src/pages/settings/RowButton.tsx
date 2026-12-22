import styles from "./RowButton.module.css";

interface RowButtonProps {
  label: string;
  detail?: string;
  /** Such as "Edit". */
  value?: string;
  action: () => void;
  disabled?: boolean;
}

/** A line of a Group that is tapped as a whole and has a second, quieter line. */
const RowButton = ({ label, detail, value, action, disabled = false }: RowButtonProps) => (
  <button type="button" className={styles.row} onClick={action} disabled={disabled}>
    <span className={styles.label}>
      {label}
      {detail && <span className={styles.detail}>{detail}</span>}
    </span>
    {value && <span className={styles.value}>{value}</span>}
  </button>
);

export default RowButton;
