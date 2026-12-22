import { useSyncExternalStore } from "react";

import type { ApiError } from "../api/client";
import styles from "./Toasts.module.css";

interface Toast {
  id: number;
  text: string;
  isError: boolean;
}

const LASTS_MS = 4_000;
// Long enough to read a sentence twice
const ERROR_LASTS_MS = 8_000;

let toasts: readonly Toast[] = [];
let lastId = 0;
const listeners = new Set<() => void>();

const setToasts = (next: readonly Toast[]) => {
  toasts = next;
  listeners.forEach((listener) => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

const dismiss = (id: number) => setToasts(toasts.filter((toast) => toast.id !== id));

const show = (text: string, isError: boolean) => {
  const id = ++lastId;
  // One failure said by several requests is said once
  setToasts([...toasts.filter((toast) => toast.text !== text), { id, text, isError }]);
  setTimeout(() => dismiss(id), isError ? ERROR_LASTS_MS : LASTS_MS);
};

/** Says that something worked which the page does not already show, such as "Deleted Summer". */
export const notify = (text: string) => show(text, false);

/** Says why something failed. A display that has locked the phone out says so with its Enter PIN page. */
export const notifyError = (error: ApiError) => {
  if (!error.isLocked) show(error.message, true);
};

/** The messages, above the tab bar. Rendered once, by App. */
const Toasts = () => {
  const shown = useSyncExternalStore(subscribe, () => toasts);

  return (
    <div className={styles.toasts} role="status">
      {shown.map((toast) => (
        <div key={toast.id} className={toast.isError ? `${styles.toast} ${styles.error}` : styles.toast}>
          <span>{toast.text}</span>
          <button type="button" className={styles.dismiss} onClick={() => dismiss(toast.id)}>
            Dismiss
          </button>
        </div>
      ))}
    </div>
  );
};

export default Toasts;
