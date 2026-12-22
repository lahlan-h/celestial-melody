import type { Status, UpdatePhase, UpdaterStatus } from "../../api/types";

/** The part of an install the owner can follow, in order. */
export const INSTALL_STEPS = [
  { phase: "preparing", text: "Getting ready" },
  { phase: "downloading", text: "Downloading it" },
  { phase: "verifying", text: "Checking the download" },
  { phase: "testing", text: "Trying it out" },
  { phase: "switching", text: "Restarting into it" },
  { phase: "confirming", text: "Making sure it works" },
] as const satisfies readonly { phase: UpdatePhase; text: string }[];

/** What the Software sheet shows. */
export type UpdateState =
  | { kind: "unavailable" }
  | { kind: "checking" }
  | { kind: "installing"; stepIndex: number }
  | { kind: "reverting" }
  | { kind: "available"; version: string; /** Why a later check failed, or empty. */ checkFailure: string }
  | { kind: "check-failed"; reason: string }
  | { kind: "never-checked" }
  | { kind: "up-to-date" };

export const readUpdateState = ({ status }: Status["updater"]): UpdateState => {
  if (status === null) return { kind: "unavailable" };
  if (status.phase === "checking") return { kind: "checking" };
  if (status.phase === "reverting") return { kind: "reverting" };
  if (status.phase !== "idle") {
    return { kind: "installing", stepIndex: INSTALL_STEPS.findIndex(({ phase }) => phase === status.phase) };
  }
  // A version found earlier can still be installed when a later check has failed
  if (status.available) {
    return { kind: "available", version: status.available.version, checkFailure: status.error };
  }
  if (status.error) return { kind: "check-failed", reason: status.error };
  return { kind: status.checked_at === "" ? "never-checked" : "up-to-date" };
};

const nameVersion = (version: string, fallback: string) => (version === "" ? fallback : `version ${version}`);

export interface ResultDescription {
  title: string;
  /** Why, in the updater's words, or empty. */
  reason: string;
  isFailure: boolean;
}

/** Says how the last change of version ended. The updater can no longer know a version it has deleted. */
export const describeResult = (last: NonNullable<UpdaterStatus["last_result"]>): ResultDescription => {
  const target = nameVersion(last.to_version, "the new version");
  switch (last.result) {
    case "installed":
      // The updater gives a reason with this only when the owner went back
      return last.reason === ""
        ? { title: `Installed ${target}`, reason: "", isFailure: false }
        : { title: `Went back to ${nameVersion(last.to_version, "the version before")}`, reason: "", isFailure: false };
    case "rolled_back":
      return {
        title: `Tried ${target} and went back to ${nameVersion(last.from_version, "the version before")}`,
        reason: last.reason,
        isFailure: true,
      };
    case "refused":
      return { title: `Couldn't install ${target}`, reason: last.reason, isFailure: true };
    case "interrupted":
      return { title: `Didn't finish installing ${target}`, reason: last.reason, isFailure: true };
  }
};

/** Names the version "go back" leads to, or null when there is none to go back to. */
export const findWayBack = (updater: UpdaterStatus): string | null => {
  const { running, pending, previous, last_result: last, data_usable: isDataUsable } = updater;
  if (!isDataUsable || running === null || running.slot === "factory" || pending !== "") return null;
  // Once the display has fallen back to the previous version, that is the one it would leave
  if (previous === "" || running.slot === "previous") return "the version it was made with";
  const isKnown = last?.result === "installed" && last.to_version === updater.version && last.from_version !== "";
  return isKnown ? `version ${last.from_version}` : "the version before";
};

/** What the owner should hear of without asking, or null. */
export type UpdateNews = "installing" | "reverting" | "failed" | "ready" | null;

export const readUpdateNews = (updater: Status["updater"]): UpdateNews => {
  const { status } = updater;
  if (status === null) return null;
  const { kind } = readUpdateState(updater);
  if (kind === "installing" || kind === "reverting") return kind;

  const { available, checked_at: checkedAt, last_result: last } = status;
  if (last && describeResult(last).isFailure) {
    // It stops being news once there is another version to install, or a later check found nothing
    const isOver = available
      ? last.to_version !== "" && available.version !== last.to_version
      : Date.parse(checkedAt) > Date.parse(last.at);
    if (!isOver) return "failed";
  }
  return available ? "ready" : null;
};
