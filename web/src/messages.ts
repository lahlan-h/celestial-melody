import type { ApiError } from "./api/client";
import { isSheetOpen, subscribeToHistory } from "./router/history";

export interface Message {
  text: string;
  undo?: () => void;
  isFailure?: boolean;
}

const LASTS_MS = 2_600;
const UNDO_LASTS_MS = 7_000;
/** After it waited behind a sheet, it has been seen before. */
const UNDO_STILL_LASTS_MS = 5_000;
// Long enough to read a sentence twice
const FAILURE_LASTS_MS = 8_000;

let shown: Message | null = null;
/** One with an Undo that a sheet came to lie over. */
let waiting: Message | null = null;
let ending: ReturnType<typeof setTimeout> | undefined;
const listeners = new Set<() => void>();

const show = (message: Message | null, lastsMs = 0) => {
  clearTimeout(ending);
  shown = message;
  if (message) ending = setTimeout(() => show(null), lastsMs);
  listeners.forEach((listener) => listener());
};

/**
 * Says that something worked which the page does not already show, such as "Summer deleted", with the way back if
 * there is one. While a sheet is open and staying nothing is said: the sheet says it itself.
 */
export const notify = (text: string, undo?: () => void) => {
  if (isSheetOpen()) return;
  waiting = null;
  show({ text, undo }, undo ? UNDO_LASTS_MS : LASTS_MS);
};

/** Says why something failed, over a sheet too. A display that has locked the phone out says so with its PIN page. */
export const notifyError = (error: ApiError) => {
  if (!error.isLocked) show({ text: error.message, isFailure: true }, FAILURE_LASTS_MS);
};

/** Takes the way back that a message offers. */
export const takeBack = ({ undo }: Message) => {
  show(null);
  undo?.();
};

/** Takes a failure away before its time, because the owner is doing the next thing. */
export const dropFailure = () => {
  if (shown?.isFailure) show(null);
};

/** Takes the message away for good, because the page it was about is left. */
export const dropMessage = () => {
  waiting = null;
  show(null);
};

let wasSheetOpen = isSheetOpen();
subscribeToHistory(() => {
  if (wasSheetOpen === isSheetOpen()) return;
  wasSheetOpen = isSheetOpen();
  if (wasSheetOpen) {
    waiting = shown?.undo ? shown : null;
    show(null);
  } else if (waiting && shown === null) {
    show(waiting, UNDO_STILL_LASTS_MS);
    waiting = null;
  }
});

export const messageStore = {
  read: () => shown,
  subscribe: (listener: () => void) => {
    listeners.add(listener);
    return () => listeners.delete(listener);
  },
};
