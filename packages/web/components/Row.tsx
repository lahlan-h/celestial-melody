import type { CSSProperties, ReactNode } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface RowProps {
  label: string;
  value?: string;
  isGood?: boolean;
  children?: ReactNode;
}

/**
 * One labelled line of a Group, with a value or a control on its right.
 */
const Row = ({ label, value, isGood = false, children }: RowProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors);

  return (
    <div style={styles.row}>
      <span>{label}</span>
      {value !== undefined && <span style={isGood ? styles.goodValue : styles.value}>{value}</span>}
      {children}
    </div>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    row: {
      display: "flex",
      alignItems: "center",
      justifyContent: "space-between",
      gap: 12,
      minHeight: 50,
      padding: "0 16px",
      backgroundColor: colors.surface,
    },
    value: { color: colors.textMuted, textAlign: "right" },
    goodValue: { color: colors.success, textAlign: "right" },
  }) satisfies Record<string, CSSProperties>;

export default Row;
