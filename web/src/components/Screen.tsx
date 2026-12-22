import { useSyncExternalStore } from "react";
import type { ReactNode } from "react";

import { savingStore, type SavingState } from "../api/client";
import ThemedIcon from "./ThemedIcon";
import styles from "./Screen.module.css";

interface ScreenProps {
  children: ReactNode;
  /** The gates' main button, at the foot of the screen. */
  footer?: ReactNode;
  tabBar?: ReactNode;
}

const SAVING_WORDS: Record<SavingState, string> = { idle: "", saving: "Saving…", saved: "Saved" };

/**
 * The shell of every screen: the logo and name on top, and what the header says about changes being sent.
 */
const Screen = ({ children, footer, tabBar }: ScreenProps) => {
  const savingState = useSyncExternalStore(savingStore.subscribe, savingStore.read);

  return (
    <div className={styles.screen}>
      <header className={styles.header}>
        <ThemedIcon name="celestial-melody" size={28} />
        Celestial Melody
        <span className={styles.saving} data-state={savingState} role="status">
          {SAVING_WORDS[savingState]}
        </span>
      </header>
      <main className={styles.content}>{children}</main>
      {footer && <footer className={styles.footer}>{footer}</footer>}
      {tabBar}
    </div>
  );
};

export default Screen;
