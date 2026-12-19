import type { CSSProperties } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface ToggleProps {
  label: string;
  isOn: boolean;
  setIsOn: (isOn: boolean) => void;
}

const TRACK_WIDTH = 51;
const TRACK_HEIGHT = 31;
const KNOB_INSET = 2;
const KNOB_SIZE = TRACK_HEIGHT - KNOB_INSET * 2;

/**
 * An on/off switch, made to sit on the right of a Row.
 */
const Toggle = ({ label, isOn, setIsOn }: ToggleProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors, isOn);

  return (
    <button
      type="button"
      role="switch"
      aria-checked={isOn}
      aria-label={label}
      style={styles.track}
      onClick={() => setIsOn(!isOn)}
    >
      <span style={styles.knob} />
    </button>
  );
};

const createStyles = (colors: ColorScheme, isOn: boolean) =>
  ({
    track: {
      position: "relative",
      width: TRACK_WIDTH,
      height: TRACK_HEIGHT,
      padding: 0,
      border: "none",
      borderRadius: TRACK_HEIGHT / 2,
      backgroundColor: isOn ? colors.gradients.success[0] : colors.border,
      transition: "background-color 0.2s",
    },
    knob: {
      position: "absolute",
      top: KNOB_INSET,
      left: isOn ? TRACK_WIDTH - KNOB_SIZE - KNOB_INSET : KNOB_INSET,
      width: KNOB_SIZE,
      height: KNOB_SIZE,
      borderRadius: "50%",
      backgroundColor: "#FFFFFF",
      transition: "left 0.2s",
    },
  }) satisfies Record<string, CSSProperties>;

export default Toggle;
