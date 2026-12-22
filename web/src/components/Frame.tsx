import { useSyncExternalStore } from "react";
import type { ReactNode } from "react";

import { savingStore } from "../api/client";
import ThemedIcon from "./ThemedIcon";
import styles from "./Frame.module.css";

interface FrameProps {
  children: ReactNode;
  navigation: ReactNode;
  /** Puts it out of reach while a sheet lies over it. */
  isCovered: boolean;
}

/** What stands round every page: the logo and name on top, and the dial at the foot. */
const Frame = ({ children, navigation, isCovered }: FrameProps) => {
  const savingState = useSyncExternalStore(savingStore.subscribe, savingStore.read);

  return (
    <div className={styles.frame} inert={isCovered}>
      <header className={styles.header}>
        {/* The Fly-by lands here */}
        <span className={styles.logo} data-logo>
          <ThemedIcon name="celestial-melody" size={28} />
        </span>
        Celestial Melody
        <span className={styles.saving} data-state={savingState} role="status">
          {savingState === "saving" && "Saving…"}
        </span>
      </header>
      <main className={styles.main}>{children}</main>
      {navigation}
    </div>
  );
};

export default Frame;
