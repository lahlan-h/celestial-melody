import type { ReactNode } from "react";

import styles from "./Field.module.css";

/** Two boxes side by side, such as a From and a To. */
const FieldPair = ({ children }: { children: ReactNode }) => <div className={styles.pair}>{children}</div>;

export default FieldPair;
