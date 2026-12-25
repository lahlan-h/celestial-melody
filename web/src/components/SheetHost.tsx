import { useEffect, useLayoutEffect, useRef, useState } from "react";
import type { ComponentType, PointerEvent } from "react";

import { prefersReducedMotion } from "../motion/reducedMotion";
import { closeSheets, leaveSheet, useSheets } from "../router/sheets";
import type { SheetProps } from "../sheets";
import { SheetContext } from "./Sheet";
import styles from "./SheetHost.module.css";

// As --motion-sheet, with a little to spare
const SLIDING_MS = 340;
/** Let go this far down, a sheet closes. */
const CLOSING_DISTANCE = 90;
/** The second tap of two quick ones lands on the shade, and was not meant for it. */
const DOUBLE_TAP_MS = 500;

interface SheetHostProps {
  findSheet: (name: string) => ComponentType<SheetProps> | undefined;
}

/**
 * The sheet over the page, with whatever the address of the moment says is on it. A sheet that another was opened
 * from stays as it was behind it. The keyboard is kept inside by the frame below being inert.
 */
const SheetHost = ({ findSheet }: SheetHostProps) => {
  const open = useSheets();
  const isOpen = open.length > 0;
  // What slides away is still to be seen while it does
  const [shown, setShown] = useState(open);
  if (isOpen && shown !== open) setShown(open);

  const sheet = useRef<HTMLElement>(null);
  /** What had the focus when each of the open sheets was opened, for when it closes again. */
  const openers = useRef<(Element | null)[]>([]);
  const openedAt = useRef(0);
  const held = useRef<{ from: number; by: number } | null>(null);

  useEffect(() => {
    if (isOpen) return;
    const gone = setTimeout(() => setShown([]), prefersReducedMotion() ? 0 : SLIDING_MS);
    return () => clearTimeout(gone);
  }, [isOpen]);

  useLayoutEffect(() => {
    const known = openers.current;
    if (open.length > known.length) {
      while (known.length < open.length) known.push(document.activeElement);
      openedAt.current = performance.now();
      sheet.current!.focus({ preventScroll: true });
    } else if (open.length < known.length) {
      const opener = known[open.length];
      known.length = open.length;
      if (opener instanceof HTMLElement && opener.isConnected) opener.focus({ preventScroll: true });
    } else if (open.length > 0) {
      // The page is back from behind another, such as "Couldn't reach the display", and the focus was lost with it
      sheet.current!.focus({ preventScroll: true });
    }
  }, [open]);

  useEffect(() => {
    if (!isOpen) return;
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") leaveSheet();
    };
    document.addEventListener("keydown", onKeyDown);
    return () => document.removeEventListener("keydown", onKeyDown);
  }, [isOpen]);

  // The sheet follows a thumb on its head downwards, and closes if it is let go low
  const grab = {
    onPointerDown: (event: PointerEvent<HTMLElement>) => {
      if ((event.target as Element).closest("button")) return;
      held.current = { from: event.clientY, by: 0 };
      event.currentTarget.setPointerCapture(event.pointerId);
      sheet.current!.dataset.held = "true";
    },
    onPointerMove: (event: PointerEvent<HTMLElement>) => {
      if (held.current === null) return;
      held.current.by = Math.max(0, event.clientY - held.current.from);
      sheet.current!.style.transform = `translateY(${held.current.by}px)`;
    },
    onPointerUp: () => letGo(),
    onPointerCancel: () => letGo(),
  };
  const letGo = () => {
    if (held.current === null) return;
    const { by } = held.current;
    held.current = null;
    delete sheet.current!.dataset.held;
    sheet.current!.style.transform = "";
    if (by > CLOSING_DISTANCE) closeSheets();
  };

  return (
    <>
      <div
        className={styles.shade}
        data-open={isOpen}
        data-present={shown.length > 0}
        onClick={() => {
          if (performance.now() - openedAt.current > DOUBLE_TAP_MS) closeSheets();
        }}
      />
      <section
        ref={sheet}
        className={styles.sheet}
        data-open={isOpen}
        role="dialog"
        aria-modal="true"
        aria-labelledby={shown.length > 0 ? toTitleId(shown.length) : undefined}
        tabIndex={-1}
        inert={!isOpen}
      >
        {shown.map(({ name, details }, index) => {
          const Content = findSheet(name) ?? MissingSheet;
          const depth = index + 1;
          return (
            <div key={`${depth} ${name}`} className={styles.level} hidden={depth < shown.length}>
              <SheetContext value={{ titleId: toTitleId(depth), depth, grab }}>
                <Content details={details} />
              </SheetContext>
            </div>
          );
        })}
      </section>
    </>
  );
};

/** An address from another version of the dashboard can name a sheet that this one does not have. */
const MissingSheet = () => {
  useEffect(() => {
    console.error("there is no such sheet:", window.history.state);
    closeSheets();
  }, []);
  return null;
};

const toTitleId = (depth: number) => `sheet-title-${depth}`;

export default SheetHost;
