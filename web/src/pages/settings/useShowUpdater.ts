import { useStatus } from "../../api/status";
import type { UpdaterStatus } from "../../api/types";

/** How long the updater may take to answer: a check asks the internet first. */
export const UPDATE_LIMIT_MS = 35_000;

/** Returns the way to put an answer of the updater into the status, ahead of the next poll. */
export const useShowUpdater = (): ((updater: UpdaterStatus) => void) => {
  const { change, refresh } = useStatus();

  return (updater) => {
    change((status) => ({ ...status, updater: { status: updater, error: "" } }));
    void refresh();
  };
};
