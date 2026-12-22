import type { ReactNode } from "react";

import styles from "./Heading.module.css";

interface HeadingProps {
  title: string;
  blurb?: ReactNode;
  /** The way up from a page inside another, such as an album: { text: "Photos", href: toHref("photos") }. */
  back?: { text: string; href: string };
  /** A LandingIcon, for a page that has both an icon and a way up. */
  icon?: ReactNode;
}

/** A page's one h1, with an optional line under it. */
const Heading = ({ title, blurb, back, icon }: HeadingProps) => (
  <div className={styles.heading}>
    {back && (
      <a className={styles.back} href={back.href}>
        ‹ {back.text}
      </a>
    )}
    {icon}
    <h1 className={styles.title}>{title}</h1>
    {blurb && <p className={styles.blurb}>{blurb}</p>}
  </div>
);

export default Heading;
