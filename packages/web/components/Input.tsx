import { useId } from "react";
import type { CSSProperties } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface InputProps {
  type: "text" | "pin" | "password";
  label?: string;
  value: string;
  setValue: (value: string) => void;
  placeholder: string;
}

/**
 * One text box, made to sit inside a Group. Without a label it centres what is typed.
 */
const Input = ({ type, label, value, setValue, placeholder }: InputProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors, label === undefined);
  const id = useId();
  const isPin = type === "pin";

  return (
    <div style={styles.row}>
      {label && (
        <label htmlFor={id} style={styles.label}>
          {label}
        </label>
      )}
      <input
        id={id}
        type={isPin ? "password" : type}
        inputMode={isPin ? "numeric" : undefined}
        maxLength={isPin ? 4 : undefined}
        value={value}
        placeholder={placeholder}
        aria-label={label ?? placeholder}
        onChange={(event) => setValue(event.target.value)}
        autoCapitalize="none"
        autoCorrect="off"
        spellCheck={false}
        style={styles.input}
      />
    </div>
  );
};

const createStyles = (colors: ColorScheme, isCentred: boolean) =>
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
      textAlign: isCentred ? "center" : "left",
      letterSpacing: isCentred ? 4 : undefined,
    },
  }) satisfies Record<string, CSSProperties>;

export default Input;
