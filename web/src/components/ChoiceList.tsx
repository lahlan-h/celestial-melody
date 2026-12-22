import { useId } from "react";

import type { Option } from "./Segmented";
import styles from "./ChoiceList.module.css";

interface ChoiceListProps<Value extends string> {
  /** Read out by a screen reader; the Group's title says it to everyone else. */
  label: string;
  options: readonly Option<Value>[];
  value: Value;
  setValue: (value: Value) => void;
}

/** A choice of one from several rows of a Group, each with room to say what it means. */
const ChoiceList = <Value extends string>({ label, options, value, setValue }: ChoiceListProps<Value>) => {
  const name = useId();

  return (
    <div role="radiogroup" aria-label={label} className={styles.list}>
      {options.map((option) => (
        <label key={option.value} className={styles.option}>
          <input
            type="radio"
            className="visually-hidden"
            name={name}
            checked={option.value === value}
            onChange={() => setValue(option.value)}
          />
          <span className={styles.text}>
            <span className={styles.name}>{option.name}</span>
            {option.detail && <span className={styles.detail}>{option.detail}</span>}
          </span>
          <span className={styles.mark} aria-hidden="true">
            ✓
          </span>
        </label>
      ))}
    </div>
  );
};

export default ChoiceList;
