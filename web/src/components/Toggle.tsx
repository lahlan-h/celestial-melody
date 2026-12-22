import styles from "./Toggle.module.css";

interface ToggleProps {
  label: string;
  isOn: boolean;
  setIsOn: (isOn: boolean) => void;
  disabled?: boolean;
}

/** An on/off switch, made to sit on the right of a Row. */
const Toggle = ({ label, isOn, setIsOn, disabled = false }: ToggleProps) => (
  <button
    type="button"
    role="switch"
    aria-checked={isOn}
    aria-label={label}
    className={styles.track}
    disabled={disabled}
    onClick={() => setIsOn(!isOn)}
  >
    <span className={styles.knob} />
  </button>
);

export default Toggle;
