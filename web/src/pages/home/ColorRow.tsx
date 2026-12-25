import type { ClockColor } from "../../api/types";
import { CLOCK_COLORS } from "../../display/options";
import styles from "./ColorRow.module.css";

interface ColorRowProps {
  value: ClockColor;
  setValue: (color: ClockColor) => void;
}

/** The colour of the forest's clock: each one a light on the panel's black. */
const ColorRow = ({ value, setValue }: ColorRowProps) => (
  <div className={styles.row} role="group" aria-label="Colour">
    <p className={styles.head} aria-hidden="true">
      Colour <span className={styles.chosen}>{CLOCK_COLORS[value].name}</span>
    </p>
    <div className={styles.lights}>
      {Object.entries(CLOCK_COLORS).map(([color, { name, css }]) => (
        <button
          key={color}
          type="button"
          className={styles.light}
          style={{ color: css }}
          aria-label={name}
          aria-pressed={color === value}
          onClick={() => setValue(color as ClockColor)}
        />
      ))}
    </div>
  </div>
);

export default ColorRow;
