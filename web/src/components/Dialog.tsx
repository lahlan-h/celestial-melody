import { useEffect, useId, useRef } from "react";
import type { ReactNode } from "react";

import styles from "./Dialog.module.css";

interface DialogProps {
  title: string;
  children: ReactNode;
  /** Called when the owner leaves it: Escape, a tap beside it, or the phone's back gesture for dialogs. */
  onClose: () => void;
  /** Keeps it open while something it started is under way. */
  isBusy?: boolean;
}

/** A sheet over the page: at the foot of a phone, in the middle of a laptop. It is open while it is rendered. */
const Dialog = ({ title, children, onClose, isBusy = false }: DialogProps) => {
  const dialog = useRef<HTMLDialogElement>(null);
  const titleId = useId();

  useEffect(() => {
    const element = dialog.current;
    // The browser's own modal keeps the keyboard inside it and gives the focus back afterwards
    element?.showModal();
    return () => element?.close();
  }, []);

  return (
    <dialog
      ref={dialog}
      className={styles.dialog}
      aria-labelledby={titleId}
      onCancel={(event) => {
        event.preventDefault();
        if (!isBusy) onClose();
      }}
      onClick={(event) => {
        // The backdrop belongs to the dialog element itself; everything visible is inside the sheet
        if (event.target === event.currentTarget && !isBusy) onClose();
      }}
    >
      <div className={styles.sheet}>
        <h2 id={titleId} className={styles.title}>
          {title}
        </h2>
        {children}
      </div>
    </dialog>
  );
};

export default Dialog;
