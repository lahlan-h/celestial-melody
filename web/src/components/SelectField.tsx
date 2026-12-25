import Chevron from "./Chevron";
import styles from "./Field.module.css";
import type { Choice } from "./SelectRow";

interface SelectFieldProps<Value extends string | number> {
  label: string;
  choices: readonly Choice<Value>[];
  value: Value;
  setValue: (value: Value) => void;
  disabled?: boolean;
}

/** One of a few, chosen in a form. As a setting of its own it is a SelectRow. */
const SelectField = <Value extends string | number>({
  label,
  choices,
  value,
  setValue,
  disabled,
}: SelectFieldProps<Value>) => (
  <label className={styles.field}>
    {label}
    <span className={styles.choice}>
      <select
        className={styles.box}
        value={value}
        disabled={disabled}
        onChange={(event) => setValue(choices[event.target.selectedIndex]!.value)}
      >
        {choices.map((choice) => (
          <option key={choice.value} value={choice.value}>
            {choice.name}
          </option>
        ))}
      </select>
      <Chevron className={styles.mark} />
    </span>
  </label>
);

export default SelectField;
