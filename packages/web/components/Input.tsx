import { useId } from "react";
import type { CSSProperties } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface InputProps {
  type: "text" | "pin" | "password";
  label: string;
  value: string;
  setValue: (value: string) => void;
  placeholder: string;
}

/**
 * One labelled text box, made to sit inside a Group.
 */
const Input = ({ type, label, value, setValue, placeholder }: InputProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors);
  const id = useId();
  const isPin = type === "pin";

  return (
    <div style={styles.row}>
      <label htmlFor={id} style={styles.label}>
        {label}
      </label>
      <input
        id={id}
        type={isPin ? "password" : type}
        inputMode={isPin ? "numeric" : undefined}
        maxLength={isPin ? 4 : undefined}
        value={value}
        placeholder={placeholder}
        onChange={(event) => setValue(event.target.value)}
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        style={styles.input}
      />
    </div>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    row: {
      display: "flex",
      alignItems: "center",
      gap: 12,
      minHeight: 50,
      padding: "0 16px",
      backgroundColor: colors.surface,
    },
    label: { width: 92 },
    input: {
      flex: 1,
      minWidth: 0,
      border: "none",
      background: "transparent",
      color: colors.text,
      fontSize: 17,
    },
  }) satisfies Record<string, CSSProperties>;

export default Input;
