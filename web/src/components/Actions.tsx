import type { ReactNode } from "react";

import styles from "./Buttons.module.css";

/** A line of buttons: the main one takes the room, and words stand beside it. */
const Actions = ({ children }: { children: ReactNode }) => (
  <div className={styles.actions} data-line>
    {children}
  </div>
);

export default Actions;
