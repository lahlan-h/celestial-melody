import { useLayoutEffect, useRef } from "react";

import { prefersReducedMotion } from "../motion/reducedMotion";
import { rollBall } from "../motion/tip";
import styles from "./Switch.module.css";

/** How far the ball goes, as in the style sheet. */
const TRAVEL = 22;

interface SwitchProps {
  label: string;
  isOn: boolean;
  setIsOn: (isOn: boolean) => void;
  disabled?: boolean;
  /** For the switch of the display itself: the tray tips and its ball rolls, as the picture does (see LivePicture). */
  isTipping?: boolean;
}

/** An on/off switch: a tray with a ball in it. In a list of settings use SwitchRow. */
const Switch = ({ label, isOn, setIsOn, disabled = false, isTipping = false }: SwitchProps) => {
  const tray = useRef<HTMLSpanElement>(null);
  const ball = useRef<HTMLSpanElement>(null);
  const wasOn = useRef(isOn);
  const stopRolling = useRef(() => {});

  useLayoutEffect(() => {
    if (wasOn.current === isOn) return;
    const from = isOn ? 0 : TRAVEL;
    wasOn.current = isOn;
    if (!isTipping) return;
    stopRolling.current();
    if (!prefersReducedMotion()) stopRolling.current = rollBall(tray.current!, ball.current!, from, TRAVEL - from);
  }, [isOn, isTipping]);

  return (
    <button
      type="button"
      role="switch"
      aria-checked={isOn}
      aria-label={label}
      className={styles.switch}
      disabled={disabled}
      onClick={() => setIsOn(!isOn)}
    >
      <span ref={tray} className={styles.tray}>
        <span ref={ball} className={isTipping ? styles.ball : `${styles.ball} ${styles.slides}`} />
      </span>
    </button>
  );
};

export default Switch;
