import type { ReactNode } from "react";

import styles from "./Words.module.css";

interface NoteProps {
  children: ReactNode;
  isSmall?: boolean;
  isWarning?: boolean;
}

/** A quieter line under the sentence, beside a setting or on a sheet. */
const Note = ({ children, isSmall = false, isWarning = false }: NoteProps) => (
  <p
    className={[styles.note, isSmall && styles.small, isWarning && styles.warning].filter(Boolean).join(" ")}
    data-line
  >
    {children}
  </p>
);

export default Note;
