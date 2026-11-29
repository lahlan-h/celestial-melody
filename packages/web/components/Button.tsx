import type { CSSProperties } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface ButtonProps {
  text: string;
  action: () => void;
  disabled?: boolean;
}

/**
 * The app's full-width action button.
 */
const Button = ({ text, action, disabled = false }: ButtonProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors);

  return (
    <button type="button" style={styles.button} disabled={disabled} onClick={action}>
      {text}
    </button>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    button: {
      width: "100%",
      padding: "12px 20px",
      border: `2px solid ${colors.border}`,
      borderRadius: 8,
      backgroundColor: colors.surface,
      color: colors.text,
      fontSize: 16,
      fontWeight: 600,
    },
  }) satisfies Record<string, CSSProperties>;

export default Button;
