import { useEffect, useRef, useState } from "react";

import { runBack } from "../../motion/runBack";
import type { Outlook } from "./outlook";

interface LookAhead {
  /** The moment looked at, or null for now. */
  moment: number | null;
  /** Whether the owner has found out that the sun can be moved. */
  hasLooked: boolean;
  look: (moment: number | null) => void;
  /** Lets the sun run back to where it is. */
  goBack: () => void;
}

/** Which of the coming hours the page is about. */
export const useLookAhead = ({ start, end }: Outlook): LookAhead => {
  const [wanted, setWanted] = useState<number | null>(null);
  const [hasLooked, setHasLooked] = useState(false);
  const stopRunning = useRef(() => {});

  useEffect(() => () => stopRunning.current(), []);

  const look = (next: number | null) => {
    stopRunning.current();
    setHasLooked(true);
    setWanted(next);
  };

  // While the page stays open, now comes up to the moment that was looked at
  const moment = wanted !== null && wanted > start ? Math.min(wanted, end) : null;

  const goBack = () => {
    if (moment === null) return;
    stopRunning.current();
    stopRunning.current = runBack((left) => setWanted(left === 0 ? null : start + (moment - start) * left));
  };

  return { moment, hasLooked, look, goBack };
};
