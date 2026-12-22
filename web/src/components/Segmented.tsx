import { useId } from "react";

import styles from "./Segmented.module.css";

export interface Option<Value extends string> {
  value: Value;
  name: string;
  /** What choosing it means. Shown by ChoiceList only. */
  detail?: string;
}

interface SegmentedProps<Value extends string> {
  label: string;
  options: readonly Option<Value>[];
  value: Value;
  setValue: (value: Value) => void;
  disabled?: boolean;
}

/** A choice between two to four short names, side by side under its label. For longer ones use ChoiceList. */
const Segmented = <Value extends string>({
  label,
  options,
  value,
  setValue,
  disabled = false,
}: SegmentedProps<Value>) => {
  const name = useId();

  return (
    <fieldset className={styles.field} disabled={disabled}>
      <legend className={styles.label}>{label}</legend>
      <div className={styles.track}>
        {options.map((option) => (
          <label key={option.value} className={styles.option}>
            <input
              type="radio"
              className="visually-hidden"
              name={name}
              checked={option.value === value}
              onChange={() => setValue(option.value)}
            />
            <span>{option.name}</span>
          </label>
        ))}
      </div>
    </fieldset>
  );
};

export default Segmented;
