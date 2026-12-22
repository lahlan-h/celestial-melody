import type { ReactNode } from "react";

import styles from "./Notice.module.css";

interface NoticeProps {
  tone: "info" | "warning" | "danger";
  title: string;
  children?: ReactNode;
}

/** Something about the display the owner should know, at the top of the page it matters on. */
const Notice = ({ tone, title, children }: NoticeProps) => (
  <section className={`${styles.notice} ${styles[tone]}`}>
    <p className={styles.title}>{title}</p>
    {children && <p className={styles.text}>{children}</p>}
  </section>
);

export default Notice;
