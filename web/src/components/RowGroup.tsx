import { useId } from "react";
import type { ReactNode } from "react";

import styles from "./Rows.module.css";

/** Rows that belong together, under a small title. */
const RowGroup = ({ title, children }: { title: string; children: ReactNode }) => {
  const titleId = useId();

  return (
    <section aria-labelledby={titleId}>
      <h2 id={titleId} className={styles.title} data-line>
        {title}
      </h2>
      {children}
    </section>
  );
};

export default RowGroup;
