import type { CSSProperties, ReactNode } from "react";
import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface ScreenProps {
  children: ReactNode;
  footer?: ReactNode;
}

/**
 * Shared page shell: the app name on top with the page's content beneath it.
 */
const Screen = ({ children, footer }: ScreenProps) => {
  const { colors } = useTheme();
  const styles = createStyles(colors);

  return (
    <div style={styles.screen}>
      <header style={styles.header}>Celestial Melody</header>
      <main style={styles.content}>{children}</main>
      {footer && <footer style={styles.footer}>{footer}</footer>}
    </div>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    screen: {
      display: "flex",
      flexDirection: "column",
      minHeight: "100dvh",
      backgroundColor: colors.bg,
      color: colors.text,
    },
    header: {
      padding: 12,
      textAlign: "center",
      fontSize: 20,
      fontWeight: 600,
      borderBottom: `2px solid ${colors.border}`,
    },
    content: {
      flex: 1,
      display: "flex",
      flexDirection: "column",
      gap: 16,
      padding: 20,
    },
    footer: { padding: 20 },
  }) satisfies Record<string, CSSProperties>;

export default Screen;
