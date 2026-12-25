import type { ReactNode } from "react";

import Sentence from "../../components/Sentence";
import ThemedIcon from "../../components/ThemedIcon";
import type { IconName } from "../../theme/icons";
import styles from "./GateFrame.module.css";

const ICON_SIZE = 96;

interface GateFrameProps {
  icon: IconName;
  /** What stands between the owner and the pages, in one sentence. */
  title: string;
  /** Appears only when it is still needed after a moment. */
  isPatient?: boolean;
  children?: ReactNode;
}

/** The page of a gate. It stands alone: there is no header and no navigation until the display lets the owner in. */
const GateFrame = ({ icon, title, isPatient = false, children }: GateFrameProps) => (
  <main className={isPatient ? `${styles.gate} ${styles.patient}` : styles.gate}>
    <span className={styles.icon}>
      <ThemedIcon name={icon} size={ICON_SIZE} />
    </span>
    <Sentence>{title}</Sentence>
    {children}
  </main>
);

export default GateFrame;
