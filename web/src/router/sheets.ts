import { useSyncExternalStore } from "react";

import { expectNoSheet, goBackThen, readSheets, subscribeToHistory, whenStill, writeStep, type OpenSheet } from "./history";

/**
 * Slides a sheet up: "schedule" is the default export of pages/<any page>/sheets/schedule.tsx. From a sheet that
 * is open it goes one deeper, with a way back.
 */
export const openSheet = (name: string, details: OpenSheet["details"] = {}) =>
  whenStill(() => goBackThen(0, () => writeStep("push", [...readSheets(), { name, details }])));

/** Closes the sheet on top, as the phone's Back does. */
export const leaveSheet = () =>
  whenStill(() => {
    const open = readSheets();
    if (open.length === 0) return;
    if (open.length === 1) expectNoSheet();
    goBackThen(1, () => {});
  });

/** Closes every sheet. */
export const closeSheets = () =>
  whenStill(() => {
    const { length } = readSheets();
    if (length === 0) return;
    expectNoSheet();
    goBackThen(length, () => {});
  });

/** The sheets that are open, the one on top last. */
export const useSheets = (): readonly OpenSheet[] => useSyncExternalStore(subscribeToHistory, readSheets);
