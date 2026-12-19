import { CSSProperties } from "react";
import useTheme, { ColorScheme } from "../hooks/useTheme";

interface StepProps {
  number: number;
  text: string;
}

const Step = ({ number, text }: StepProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors);

  return (
    <div style={styles.row}>
      <span style={styles.number}>{number}</span>
      <span>{text}</span>
    </div>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    row: {
      display: "flex",
      flexDirection: "row",
      alignItems: "baseline",
      gap: 12,
      padding: "12px 16px",
      backgroundColor: colors.surface,
    },
    number: { color: colors.textMuted, fontWeight: 600 },
  }) satisfies Record<string, CSSProperties>;

export default Step;
