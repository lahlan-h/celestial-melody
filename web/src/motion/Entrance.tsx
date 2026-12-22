import type { ReactNode } from "react";

import styles from "./Entrance.module.css";

/**
 * The first thing shown once the display has answered. It mounts once for each time the dashboard is loaded.
 * Its motion is plain until the owner's animation replaces it.
 */
const Entrance = ({ children }: { children: ReactNode }) => <div className={styles.entrance}>{children}</div>;

export default Entrance;
