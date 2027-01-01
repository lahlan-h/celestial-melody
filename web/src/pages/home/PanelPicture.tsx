import type { ReactNode } from "react";

import LedPicture from "../../components/LedPicture";
import styles from "./PanelPicture.module.css";

interface PanelPictureProps {
  /** A screen's picture: toScreenPicture's address. */
  src: string;
  /** The line under it, read out when it changes. */
  words: string;
  /** What can be tapped on the picture, placed by itself in the frame. */
  children?: ReactNode;
}

/** The panel at the head of a screen's sheet, which stays in view while the choices go under it. */
const PanelPicture = ({ src, words, children }: PanelPictureProps) => (
  <div className={styles.picture}>
    <div className={styles.frame}>
      <LedPicture src={src} alt="" />
      {children}
    </div>
    <p className={styles.words} aria-live="polite">
      {words}
    </p>
  </div>
);

export default PanelPicture;
