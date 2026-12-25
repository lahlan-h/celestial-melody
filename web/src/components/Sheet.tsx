import { createContext, useContext, useEffect, useRef } from "react";
import type { HTMLAttributes, ReactNode } from "react";

import { closeSheets, leaveSheet, useSheets } from "../router/sheets";
import styles from "./Sheet.module.css";

interface SheetPlace {
  titleId: string;
  /** 1 for a sheet over the page, 2 for one opened from it, and so on. */
  depth: number;
  grab: Pick<HTMLAttributes<HTMLElement>, "onPointerDown" | "onPointerMove" | "onPointerUp" | "onPointerCancel">;
}

/** Given by SheetHost to the sheets on it. */
export const SheetContext = createContext<SheetPlace | null>(null);

const usePlace = (): SheetPlace => {
  const place = useContext(SheetContext);
  if (place === null) throw new Error("a sheet can only be shown by openSheet");
  return place;
};

/**
 * Returns the way for a sheet to close itself once it has done its work. It does nothing if the owner has closed
 * the sheet meanwhile, or opened another from it.
 */
export const useLeaveSheet = (): (() => void) => {
  const { depth } = usePlace();
  const isOnTop = useRef(false);
  const openCount = useSheets().length;

  useEffect(() => {
    isOnTop.current = openCount === depth;
    return () => {
      isOnTop.current = false;
    };
  }, [openCount, depth]);

  return () => {
    if (isOnTop.current) leaveSheet();
  };
};

interface SheetProps {
  title: string;
  /**
   * How it is left. "done" closes everything, with a way back if it was opened from another sheet. "cancel" gives
   * up a form. "none" is for a question, which has its own two answers.
   */
  exit?: "done" | "cancel" | "none";
  /** In the place of "Done", such as "Close" for something that carries on. */
  doneText?: string;
  children: ReactNode;
}

/** What is on a sheet: its title, the way out and its one job. It is what a file in pages/<name>/sheets renders. */
const Sheet = ({ title, exit = "done", doneText = "Done", children }: SheetProps) => {
  const { titleId, depth, grab } = usePlace();
  const body = useRef<HTMLDivElement>(null);
  const content = useRef<HTMLDivElement>(null);

  useEffect(() => {
    const element = body.current!;
    const note = () => {
      element.dataset.more = String(element.scrollHeight - element.scrollTop - element.clientHeight > 6);
    };
    note();
    element.addEventListener("scroll", note, { passive: true });
    const resizing = new ResizeObserver(note);
    resizing.observe(element);
    resizing.observe(content.current!);
    return () => {
      element.removeEventListener("scroll", note);
      resizing.disconnect();
    };
  }, []);

  return (
    <>
      <div className={styles.grab} {...grab}>
        <div className={styles.head}>
          {exit === "done" && depth > 1 && (
            <button type="button" className={styles.back} onClick={leaveSheet}>
              Back
            </button>
          )}
          <h2 id={titleId} className={styles.title}>
            {title}
          </h2>
          {exit === "done" && (
            <button type="button" className={styles.close} onClick={closeSheets}>
              {doneText}
            </button>
          )}
          {exit === "cancel" && (
            <button type="button" className={styles.close} onClick={leaveSheet}>
              Cancel
            </button>
          )}
        </div>
      </div>
      <div ref={body} className={styles.body}>
        <div ref={content}>{children}</div>
      </div>
    </>
  );
};

export default Sheet;
