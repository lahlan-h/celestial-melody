import type { ReactNode } from "react";

import styles from "./Page.module.css";

interface PageProps {
  children: ReactNode;
  /** Lets a page of pictures or of two columns use a laptop's width. */
  isWide?: boolean;
}

/** The column a page's content sits in: the padding around it and the gaps between its parts. */
const Page = ({ children, isWide = false }: PageProps) => (
  <div className={isWide ? `${styles.page} ${styles.wide}` : styles.page}>{children}</div>
);

export default Page;
