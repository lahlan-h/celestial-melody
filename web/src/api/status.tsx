import { createContext, useCallback, useContext, useState } from "react";
import type { ReactNode } from "react";

import type { Status } from "./types";
import { useResource, type Resource } from "./useResource";

const STATUS_PATH = "/api/status";
const STATUS_POLL_MS = 5_000;
// A piece for a special day is over in seconds, and the page should not go on speaking of it
const PIECE_POLL_MS = 1_000;
// The panel follows a change with its next frame, and the status says so after that
const PANEL_FOLLOWS_MS = 400;

const StatusContext = createContext<Resource<Status> | null>(null);

/** Asks for the display's status every few seconds, once for the whole dashboard. */
export const StatusProvider = ({ children }: { children: ReactNode }) => {
  const [isPiecePlaying, setIsPiecePlaying] = useState(false);
  const status = useResource<Status>(STATUS_PATH, { pollMs: isPiecePlaying ? PIECE_POLL_MS : STATUS_POLL_MS });
  const isPlayingNow = status.data?.display?.showing === "special";
  if (isPlayingNow !== isPiecePlaying) setIsPiecePlaying(isPlayingNow);
  return <StatusContext.Provider value={status}>{children}</StatusContext.Provider>;
};

export const useStatus = (): Resource<Status> => {
  const status = useContext(StatusContext);
  if (status === null) throw new Error("useStatus must be used within a StatusProvider");
  return status;
};

/** Returns the way to have the status again once the panel shows what was just asked of the display. */
export const useFollowPanel = (): (() => Promise<void>) => {
  const { refresh } = useStatus();
  return useCallback(async () => {
    await new Promise((resolve) => setTimeout(resolve, PANEL_FOLLOWS_MS));
    await refresh();
  }, [refresh]);
};
