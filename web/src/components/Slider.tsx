import { useId, useState } from "react";
import type { CSSProperties } from "react";

import styles from "./Slider.module.css";

interface SliderProps {
  label: string;
  min: number;
  max: number;
  step?: number;
  value: number;
  /** Called once a drag ends or a key is let go, not for every step on the way: each call is a save. */
  setValue: (value: number) => void;
  /** Writes the value beside the label, for example as "60%". */
  format: (value: number) => string;
  disabled?: boolean;
}

/** A number chosen by dragging, made to sit inside a Group. */
const Slider = ({ label, min, max, step = 1, value, setValue, format, disabled = false }: SliderProps) => {
  const id = useId();
  // Where the thumb is while a finger holds it
  const [held, setHeld] = useState<number | null>(null);
  const shown = held ?? value;

  const letGo = () => {
    if (held === null) return;
    if (held !== value) setValue(held);
    setHeld(null);
  };

  return (
    <div className={styles.slider}>
      <div className={styles.words}>
        <label htmlFor={id}>{label}</label>
        <span className={styles.value}>{format(shown)}</span>
      </div>
      <input
        id={id}
        type="range"
        className={styles.range}
        style={{ "--filled": `${((shown - min) / (max - min)) * 100}%` } as CSSProperties}
        min={min}
        max={max}
        step={step}
        value={shown}
        aria-valuetext={format(shown)}
        disabled={disabled}
        onChange={(event) => setHeld(Number(event.target.value))}
        onPointerUp={letGo}
        onPointerCancel={letGo}
        onKeyUp={letGo}
        onBlur={letGo}
      />
    </div>
  );
};

export default Slider;
