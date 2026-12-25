import type { ReactNode } from "react";

import styles from "./Rows.module.css";

interface OpenRowProps {
  name: string;
  /** What it is set to now, in words. */
  note?: string;
  /** A RowSymbol, or a ThemedIcon 54 wide. */
  picture?: ReactNode;
  /** Such as "Change", for a row that does not look as if it opened something. */
  hint?: string;
  action: () => void;
}

/** A row that opens something, usually a sheet. */
const OpenRow = ({ name, note, picture, hint, action }: OpenRowProps) => (
  <button type="button" className={`${styles.row} ${styles.open}`} data-line onClick={action}>
    {picture && <span className={styles.picture}>{picture}</span>}
    <span className={styles.words}>
      <span className={styles.name}>{name}</span>
      {note && <span className={styles.note}>{note}</span>}
    </span>
    {hint && <span className={styles.hint}>{hint}</span>}
  </button>
);

export default OpenRow;
