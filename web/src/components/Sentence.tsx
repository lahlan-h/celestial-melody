import type { ReactNode } from "react";

import type { IconName } from "../theme/icons";
import ThemedIcon from "./ThemedIcon";
import styles from "./Sentence.module.css";

const ICON_SIZE = 52;

interface SentenceProps {
  /** Words, with a Word for each part that opens something. */
  children: ReactNode;
  icon?: IconName;
  /** Keeps the place of so many lines, so that what is below does not jump when the sentence changes. */
  lines?: number;
  /** Has a screen reader say it again whenever it changes. */
  isLive?: boolean;
}

/** What every page opens with: one plain sentence that says what is going on. It is the page's only h1. */
const Sentence = ({ children, icon, lines, isLive = false }: SentenceProps) => (
  <div className={styles.head} data-line>
    <h1
      className={styles.sentence}
      style={lines ? { minHeight: `${lines * 1.24}em` } : undefined}
      aria-live={isLive ? "polite" : undefined}
    >
      {children}
    </h1>
    {icon && (
      <span className={styles.icon}>
        <ThemedIcon name={icon} size={ICON_SIZE} />
      </span>
    )}
  </div>
);

export default Sentence;
