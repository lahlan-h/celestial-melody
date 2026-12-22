import type { ReactNode } from "react";

import styles from "./EmptyState.module.css";

interface EmptyStateProps {
  /** What there is none of, such as "No albums yet". */
  title: string;
  /** What to do about it. */
  text: string;
  /** The Button that does it, if there is one. */
  children?: ReactNode;
}

/** Stands where a list would be, inside a Group or on its own. */
const EmptyState = ({ title, text, children }: EmptyStateProps) => (
  <div className={styles.empty}>
    <p className={styles.title}>{title}</p>
    <p className={styles.text}>{text}</p>
    {children && <div className={styles.action}>{children}</div>}
  </div>
);

export default EmptyState;
