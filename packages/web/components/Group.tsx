import type { CSSProperties, ReactNode } from "react";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface GroupProps {
  title?: string;
  note?: string;
  children: ReactNode;
}

/**
 * A card of stacked rows, with an optional title above and note below.
 */
const Group = ({ title, note, children }: GroupProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors);

  return (
    <section style={styles.group}>
      {title && <h2 style={styles.title}>{title}</h2>}
      <div style={styles.card}>{children}</div>
      {note && <p style={styles.note}>{note}</p>}
    </section>
  );
};

const createStyles = (colors: ColorScheme) => {
  const caption = { margin: "0 16px", fontSize: 13, color: colors.textMuted };

  return {
    group: { display: "flex", flexDirection: "column", gap: 8 },
    title: { ...caption, fontWeight: 400, textTransform: "uppercase" },
    note: caption,
    card: {
      display: "flex",
      flexDirection: "column",
      gap: 1, // Shows separated children by a thin line
      backgroundColor: colors.border,
      borderRadius: 12,
      overflow: "hidden",
    },
  } satisfies Record<string, CSSProperties>;
};

export default Group;
