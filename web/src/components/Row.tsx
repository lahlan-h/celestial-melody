import type { ReactNode } from "react";

import styles from "./Row.module.css";

interface RowProps {
  label: string;
  /** A second, quieter line under the label. */
  detail?: string;
  value?: string;
  isGood?: boolean;
  /** Makes the whole row a link to another page. */
  href?: string;
  /** A control on the right. */
  children?: ReactNode;
}

/** One labelled line of a Group, with a value or a control on its right. */
const Row = ({ label, detail, value, isGood = false, href, children }: RowProps) => {
  const content = (
    <>
      <span className={styles.label}>
        {label}
        {detail && <span className={styles.detail}>{detail}</span>}
      </span>
      {value !== undefined && <span className={isGood ? styles.goodValue : styles.value}>{value}</span>}
      {children}
      {href && (
        <span className={styles.chevron} aria-hidden="true">
          ›
        </span>
      )}
    </>
  );

  return href ? (
    <a className={`${styles.row} ${styles.link}`} href={href}>
      {content}
    </a>
  ) : (
    <div className={styles.row}>{content}</div>
  );
};

export default Row;
