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
  const styles = createStyles(colors, disabled);

  return (
    <button type="button" style={styles.button} disabled={disabled} onClick={action}>
      {text}
    </button>
  );
};

const createStyles = (colors: ColorScheme, disabled: boolean) =>
  ({
    button: {
      width: "100%",
      padding: "12px 20px",
      border: "none",
      borderRadius: 8,
      background: `linear-gradient(${colors.gradients.primary[0]}, ${colors.gradients.primary[1]})`,
      color: "#FFFFFF",
      fontSize: 16,
      fontWeight: 600,
      opacity: disabled ? 0.5 : 1,
    },
  }) satisfies Record<string, CSSProperties>;

export default Button;
