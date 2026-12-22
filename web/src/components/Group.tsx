import { useId } from "react";
import type { ReactNode } from "react";

import styles from "./Group.module.css";

interface GroupProps {
  title?: string;
  note?: ReactNode;
  children: ReactNode;
}

/** A card of stacked rows, with an optional caption above and note below. */
const Group = ({ title, note, children }: GroupProps) => {
  const titleId = useId();

  return (
    <section className={styles.group} aria-labelledby={title && titleId}>
      {title && (
        <h2 id={titleId} className={styles.title}>
          {title}
        </h2>
      )}
      <div className={styles.card}>{children}</div>
      {note && <p className={styles.note}>{note}</p>}
    </section>
  );
};

export default Group;
