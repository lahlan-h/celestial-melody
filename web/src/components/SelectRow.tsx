import Chevron from "./Chevron";
import styles from "./Rows.module.css";

export interface Choice<Value extends string | number> {
  value: Value;
  name: string;
}

interface SelectRowProps<Value extends string | number> {
  name: string;
  note?: string;
  /** Has to include the value there is now. */
  choices: readonly Choice<Value>[];
  value: Value;
  setValue: (value: Value) => void;
}

/** A setting that is one of a few. It opens the phone's own list. */
const SelectRow = <Value extends string | number>({ name, note, choices, value, setValue }: SelectRowProps<Value>) => (
  <label className={styles.row} data-line>
    <span className={styles.words}>
      <span className={styles.name}>{name}</span>
      {note && <span className={styles.note}>{note}</span>}
    </span>
    <span className={styles.choice}>
      <select
        className={styles.select}
        value={value}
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

export default SelectRow;
