import type { ReactNode } from "react";

import styles from "./ErrorText.module.css";

/** Why something the owner just did was turned down, under the thing they did it with. */
const ErrorText = ({ children }: { children: ReactNode }) => (
  <p className={styles.error} role="alert">
    {children}
  </p>
);

export default ErrorText;
