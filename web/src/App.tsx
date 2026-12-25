import { Activity, useCallback, useEffect, useMemo, useReducer, useRef, useState } from "react";

import { get, onTrouble } from "./api/client";
import type { Session } from "./api/types";
import { clearResources } from "./api/useResource";
import Messages from "./components/Messages";
import { chooseView, INITIAL_GATE, reduceGate, type GateView } from "./gate";
import { GateContext } from "./gateActions";
import Sky from "./motion/Sky";
import Connecting from "./pages/gates/Connecting";
import EnterPin from "./pages/gates/EnterPin";
import Setup from "./pages/gates/Setup";
import Unreachable from "./pages/gates/Unreachable";
import WasReset from "./pages/gates/WasReset";
import WatchDisplay from "./pages/gates/WatchDisplay";
import Shell from "./Shell";

const SESSION_POLL_MS = 3_000;
// An update that fails is given up after three minutes without a word; the way back takes a little longer
const RESTART_LIMIT_MS = 5 * 60_000;

// The views in which the next thing to happen comes from the display rather than from the owner
const WAITING_VIEWS: readonly GateView[] = ["connecting", "unreachable", "setup", "watch", "reset"];

/**
 * Decides how far in the owner gets: whether the display answers, whether it is set up and whether this phone
 * has entered the PIN. Only then come the pages.
 */
const App = () => {
  const [state, dispatch] = useReducer(reduceGate, INITIAL_GATE);
  const [isChecking, setIsChecking] = useState(false);
  const isCheckUnderWay = useRef(false);
  const loadedVersion = useRef<string | null>(null);
  const [restartExpectedAt, setRestartExpectedAt] = useState<number | null>(null);
  const view = chooseView(state);

  /** Reloads the page when the display runs another version than the one this page came from. */
  const compareVersion = useCallback((version: string) => {
    loadedVersion.current ??= version;
    if (version !== loadedVersion.current) window.location.reload();
  }, []);

  const checkSession = useCallback(async ({ isSilenceIgnored = false } = {}) => {
    if (isCheckUnderWay.current) return;
    isCheckUnderWay.current = true;
    setIsChecking(true);
    try {
      const session = await get<Session>("/api/session");
      compareVersion(session.version);
      if (session.locked) clearResources();
      dispatch({ type: "session", session });
    } catch {
      if (!isSilenceIgnored) dispatch({ type: "unreachable" });
    } finally {
      isCheckUnderWay.current = false;
      setIsChecking(false);
    }
  }, [compareVersion]);

  // One lost request proves nothing, so the gates close only when the session cannot be read either
  useEffect(() => onTrouble(() => void checkSession()), [checkSession]);

  useEffect(() => {
    void checkSession();
  }, [checkSession]);

  // The PIN may be taken away, or the display reset, on another phone. A display that is only silent leaves the PIN page
  // as it is, for what was typed on it and for the way back from a forgotten PIN.
  useEffect(() => {
    const isLocked = view === "locked";
    if (!isLocked && !WAITING_VIEWS.includes(view)) return;
    const poll = setInterval(() => void checkSession({ isSilenceIgnored: isLocked }), SESSION_POLL_MS);
    return () => clearInterval(poll);
  }, [view, checkSession]);

  const expectRestart = useCallback(() => setRestartExpectedAt(performance.now()), []);
  const { session } = state;
  const actions = useMemo(
    () =>
      session && {
        session,
        checkSession: () => void checkSession(),
        expectRestart,
        deviceWasReset: () => dispatch({ type: "device-reset" }),
      },
    [session, checkSession, expectRestart],
  );

  const isRestarting =
    view === "unreachable" &&
    restartExpectedAt !== null &&
    performance.now() - restartExpectedAt < RESTART_LIMIT_MS;
  // Both are kept behind the pages that take their place, so that nothing typed or half done is lost with the
  // connection, and Wi-Fi details that did not work can be corrected rather than typed again
  const isBehindAnother = view === "unreachable" || view === "watch";
  const isBeingSetUp = session !== null && session.setup !== "done";
  const isSetupKept = view === "setup" || (isBehindAnother && isBeingSetUp);
  const isShellKept = view === "app" || (view === "unreachable" && session?.setup === "done" && !session.locked);

  return (
    <>
      <Sky />
      {view === "connecting" && <Connecting />}
      {view === "unreachable" && (
        <Unreachable
          isRestarting={isRestarting}
          isSettingUp={isBeingSetUp}
          isChecking={isChecking}
          retry={() => void checkSession()}
        />
      )}
      {isSetupKept && (
        <Activity mode={view === "setup" ? "visible" : "hidden"}>
          <Setup hasJoinFailed={state.hasJoinFailed} onSent={() => dispatch({ type: "details-sent" })} />
        </Activity>
      )}
      {view === "watch" && <WatchDisplay />}
      {view === "reset" && <WasReset />}
      {view === "locked" && <EnterPin onUnlocked={() => void checkSession()} />}
      {isShellKept && actions && (
        <Activity mode={view === "app" ? "visible" : "hidden"}>
          <GateContext value={actions}>
            <Shell onVersion={compareVersion} />
          </GateContext>
        </Activity>
      )}
      <Messages />
    </>
  );
};

export default App;
