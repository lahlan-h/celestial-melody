import { useEffect, useRef } from "react";
import type { ReactNode } from "react";

import styles from "./PageTransition.module.css";

interface PageTransitionProps {
  /** The address of the page being shown. A new one is a page change. */
  address: string;
  children: ReactNode;
}

/**
 * The one place every page change passes through. Its motion is plain until the owner's animation replaces it.
 */
const PageTransition = ({ address, children }: PageTransitionProps) => {
  const container = useRef<HTMLDivElement>(null);
  const shownAddress = useRef(address);

  useEffect(() => {
    if (shownAddress.current === address) return;
    shownAddress.current = address;
    window.scrollTo(0, 0);
    // A screen reader starts reading the new page rather than staying on the link that led to it
    container.current?.focus({ preventScroll: true });
  }, [address]);

  return (
    <div ref={container} key={address} tabIndex={-1} className={styles.page}>
      {children}
    </div>
  );
};

export default PageTransition;
