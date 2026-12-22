import styles from "./Rows.module.css";
import Switch from "./Switch";

interface SwitchRowProps {
  name: string;
  /** What it does, where the name does not say it. */
  note?: string;
  isOn: boolean;
  setIsOn: (isOn: boolean) => void;
  disabled?: boolean;
}

/** A setting that is on or off. */
const SwitchRow = ({ name, note, isOn, setIsOn, disabled }: SwitchRowProps) => (
  <div className={styles.row} data-line>
    <span className={styles.words}>
      <span className={styles.name}>{name}</span>
      {note && <span className={styles.note}>{note}</span>}
    </span>
    <Switch label={name} isOn={isOn} setIsOn={setIsOn} disabled={disabled} />
  </div>
);

export default SwitchRow;
