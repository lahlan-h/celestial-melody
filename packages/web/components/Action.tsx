import type { CSSProperties } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface ActionProps {
  text: string;
  action: () => void;
  isDestructive?: boolean;
}

/**
 * A line of a Group that does something when tapped.
 */
const Action = ({ text, action, isDestructive = false }: ActionProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors, isDestructive);

  return (
    <button type="button" style={styles.action} onClick={action}>
      {text}
    </button>
  );
};

const createStyles = (colors: ColorScheme, isDestructive: boolean) =>
  ({
    action: {
      minHeight: 50,
      padding: "0 16px",
      border: "none",
      backgroundColor: colors.surface,
      color: isDestructive ? colors.danger : colors.text,
      fontSize: 16,
      fontWeight: isDestructive ? 400 : 600,
      textAlign: "left",
    },
  }) satisfies Record<string, CSSProperties>;

export default Action;
