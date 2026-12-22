import { expect, test } from "vitest";

import type { UpdaterStatus } from "../../api/types";
import { describeResult, findWayBack, readUpdateNews, readUpdateState, type UpdateNews, type UpdateState } from "./updateState";

const IDLE: UpdaterStatus = {
  version: "0.4.0",
  running: { id: "a", slot: "current" },
  current: "a",
  previous: "b",
  pending: "",
  data_usable: true,
  data_mounted: true,
  phase: "idle",
  available: null,
  checked_at: "2026-12-22T01:00:00Z",
  last_result: null,
  error: "",
};
const NEWER = { id: "c", version: "0.4.1" };
type Result = NonNullable<UpdaterStatus["last_result"]>;

test.each<[string, Partial<UpdaterStatus>, UpdateState]>([
  ["a check that found nothing", {}, { kind: "up-to-date" }],
  ["no check since the start", { checked_at: "" }, { kind: "never-checked" }],
  ["a check under way", { phase: "checking" }, { kind: "checking" }],
  ["a newer version", { available: NEWER }, { kind: "available", version: "0.4.1", checkFailure: "" }],
  ["a failed check", { error: "no answer" }, { kind: "check-failed", reason: "no answer" }],
  [
    "a failed check after one that found something",
    { available: NEWER, error: "no answer" },
    { kind: "available", version: "0.4.1", checkFailure: "no answer" },
  ],
  ["the download", { available: NEWER, phase: "downloading" }, { kind: "installing", stepIndex: 1 }],
  ["the start of an install", { available: NEWER, phase: "preparing" }, { kind: "installing", stepIndex: 0 }],
  ["going back", { phase: "reverting" }, { kind: "reverting" }],
  ["the trial after the restart", { phase: "confirming" }, { kind: "installing", stepIndex: 5 }],
])("%s is read from the updater", (_, change, state) => {
  expect(readUpdateState({ status: { ...IDLE, ...change }, error: "" })).toEqual(state);
});

test("an updater that does not answer is not an up-to-date display", () => {
  expect(readUpdateState({ status: null, error: "it did not answer" })).toEqual({ kind: "unavailable" });
});

test.each<[Partial<Result>, string, boolean]>([
  [{ result: "installed" }, "Installed version 0.4.1", false],
  [{ result: "installed", reason: "reverted by the user", to_version: "0.3.9" }, "Went back to version 0.3.9", false],
  [{ result: "rolled_back", reason: "no panel" }, "Tried version 0.4.1 and went back to version 0.4.0", true],
  [{ result: "rolled_back", from_version: "" }, "Tried version 0.4.1 and went back to the version before", true],
  [{ result: "refused", reason: "no space" }, "Couldn't install version 0.4.1", true],
  [{ result: "interrupted", to_version: "" }, "Didn't finish installing the new version", true],
])("%j is described", (change, title, isFailure) => {
  const last = { at: "", result: "installed", reason: "", from_version: "0.4.0", to_version: "0.4.1", ...change };
  expect(describeResult(last as Result)).toMatchObject({ title, isFailure });
});

test.each<[string, Partial<UpdaterStatus>, string | null]>([
  ["a version whose name is not known", {}, "the version before"],
  [
    "the version the last install replaced",
    { last_result: { at: "", result: "installed", reason: "", from_version: "0.3.9", to_version: "0.4.0" } },
    "version 0.3.9",
  ],
  [
    "not the version of an install that failed",
    { last_result: { at: "", result: "refused", reason: "", from_version: "0.4.0", to_version: "0.4.1" } },
    "the version before",
  ],
  ["the first version when none came between", { previous: "" }, "the version it was made with"],
  [
    "the first version when the display has gone back once by itself",
    { running: { id: "b", slot: "previous" } },
    "the version it was made with",
  ],
  ["nothing from the first version", { running: { id: "", slot: "factory" } }, null],
  ["nothing while a version is on trial", { pending: "c" }, null],
  ["nothing without a usable card", { data_usable: false }, null],
])("going back leads to %s", (_, change, wayBack) => expect(findWayBack({ ...IDLE, ...change })).toBe(wayBack));

const FAILED: Result = {
  at: "2026-12-22T00:30:00Z", result: "rolled_back", reason: "no panel", from_version: "0.4.0", to_version: "0.4.1",
};

test.each<[string, Partial<UpdaterStatus>, UpdateNews]>([
  ["nothing newer is no news", {}, null],
  ["a check under way is no news", { phase: "checking" }, null],
  ["a newer version", { available: NEWER }, "ready"],
  ["an install under way, whatever went before", { phase: "testing", last_result: FAILED }, "installing"],
  ["going back is not an install", { phase: "reverting", last_result: FAILED }, "reverting"],
  ["a failure with the same version still on offer", { available: NEWER, last_result: FAILED }, "failed"],
  ["a failure nobody has checked since", { checked_at: "", last_result: FAILED }, "failed"],
  ["a later check that found nothing ends it", { last_result: FAILED }, null],
  ["another version ends it", { available: { id: "d", version: "0.4.2" }, last_result: FAILED }, "ready"],
  ["an install that went well is no news", { last_result: { ...FAILED, result: "installed", reason: "" } }, null],
])("the news is right: %s", (_, change, news) => {
  expect(readUpdateNews({ status: { ...IDLE, ...change }, error: "" })).toBe(news);
});
