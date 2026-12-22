import { createContext, useContext } from "react";
import type { ReactNode } from "react";

import type { Status } from "./types";
import { useResource, type Resource } from "./useResource";

const STATUS_PATH = "/api/status";
const STATUS_POLL_MS = 5_000;

const StatusContext = createContext<Resource<Status> | null>(null);

/** Asks for the display's status every few seconds, once for the whole dashboard. */
export const StatusProvider = ({ children }: { children: ReactNode }) => {
  const status = useResource<Status>(STATUS_PATH, { pollMs: STATUS_POLL_MS });
  return <StatusContext.Provider value={status}>{children}</StatusContext.Provider>;
};

export const useStatus = (): Resource<Status> => {
  const status = useContext(StatusContext);
  if (status === null) throw new Error("useStatus must be used within a StatusProvider");
  return status;
};
