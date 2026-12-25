import type { Session } from "./api/types";

/**
 * What the dashboard knows about getting in. The details are the home Wi-Fi's, sent from the Setup page:
 * "tried" once the display has had the time to act on them.
 */
export interface GateState {
  session: Session | null;
  isReachable: boolean;
  details: "none" | "sent" | "tried";
  /** The last details sent did not work. */
  hasJoinFailed: boolean;
  isReset: boolean;
}

export type GateEvent =
  | { type: "session"; session: Session }
  | { type: "unreachable" }
  | { type: "details-sent" }
  | { type: "device-reset" };

export type GateView = "connecting" | "unreachable" | "setup" | "watch" | "reset" | "locked" | "app";

export const INITIAL_GATE: GateState = {
  session: null,
  isReachable: true,
  details: "none",
  hasJoinFailed: false,
  isReset: false,
};

export const reduceGate = (state: GateState, event: GateEvent): GateState => {
  switch (event.type) {
    case "session":
      return { ...state, session: event.session, isReachable: true, ...followSetup(state, event.session.setup) };
    case "unreachable":
      // Between sending the details and joining, the display switches off the hotspot the phone is on
      return { ...state, isReachable: false, details: state.details === "none" ? "none" : "tried" };
    case "details-sent":
      return { ...state, details: "sent", hasJoinFailed: false };
    case "device-reset":
      return { ...state, isReset: true };
  }
};

const followSetup = (state: GateState, setup: Session["setup"]): Partial<GateState> => {
  switch (setup) {
    case "done":
      // Before it begins with a reset the display answers as it did. Once it has been silent, "done" means that it is
      // set up again, or never got to the reset.
      return { details: "none", hasJoinFailed: false, isReset: state.isReset && state.isReachable };
    case "joining":
      return { details: "tried", isReset: false };
    case "needed":
      // The first "needed" after sending may only mean that the display has not begun yet. The next one, a poll
      // later, means that it is waiting for details again.
      if (state.details === "sent") return { details: "tried", isReset: false };
      if (state.details === "tried") return { details: "none", hasJoinFailed: true, isReset: false };
      return { isReset: false };
  }
};

export const chooseView = (state: GateState): GateView => {
  if (state.isReset) return "reset";
  if (state.details !== "none") return "watch";
  if (!state.isReachable) return "unreachable";
  if (state.session === null) return "connecting";
  if (state.session.setup !== "done") return "setup";
  return state.session.locked ? "locked" : "app";
};
