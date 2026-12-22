import { createContext, useContext } from "react";

import type { Session } from "./api/types";

/** What a page tells the gates in App.tsx, which decide whether pages are shown at all. */
export interface GateActions {
  session: Session;
  /** Asks again who may come in, for a page that has just set or changed the PIN. */
  checkSession: () => void;
  /**
   * Call before asking the display to restart. For the next few minutes an unanswered request then reads as
   * "The display is restarting". A page need not call it for an update it can see in the status.
   */
  expectRestart: () => void;
  /** Call once a reset has been accepted. The dashboard then points at the QR code on the display. */
  deviceWasReset: () => void;
}

export const GateContext = createContext<GateActions | null>(null);

export const useGate = (): GateActions => {
  const actions = useContext(GateContext);
  if (actions === null) throw new Error("useGate must be used inside the gates");
  return actions;
};
