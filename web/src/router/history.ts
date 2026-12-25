// The browser's history, one step for each step into the dashboard: a page, an album, a sheet, a sheet opened from
// a sheet. The phone's Back therefore always undoes the last step in. A step carries the sheets that are open at
// it, and how many steps of ours are below it: only those may be gone back over.

export interface OpenSheet {
  name: string;
  /** What the sheet is about, such as an album's id. */
  details: Readonly<Record<string, string>>;
}

export interface Step {
  depth: number;
  sheets: readonly OpenSheet[];
}

const FIRST_STEP: Step = { depth: 0, sheets: [] };

// The page decides where it is scrolled to
window.history.scrollRestoration = "manual";

const readStep = (): Step => (window.history.state as Step | null) ?? FIRST_STEP;

const listeners = new Set<() => void>();
let sheets = readStep().sheets;
/** The way back that is under way. The browser takes it in its own time, and says so with an event. */
let goingBack: Promise<void> | null = null;
/** The address to show meanwhile, so that no page on the way flashes past. */
let addressLeft = "";
let isSheetWanted = sheets.length > 0;

const publish = () => {
  sheets = readStep().sheets;
  isSheetWanted = sheets.length > 0;
  listeners.forEach((listener) => listener());
};

const follow = () => {
  if (goingBack === null) publish();
};
window.addEventListener("popstate", follow);
window.addEventListener("hashchange", follow);

export const subscribeToHistory = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

export const readAddress = (): string => (goingBack === null ? window.location.hash : addressLeft);
export const readSheets = (): readonly OpenSheet[] => sheets;
/** Whether a sheet is open and staying: one that has been told to close is not. */
export const isSheetOpen = (): boolean => isSheetWanted;

/** Does it now, or as soon as the browser has gone back as far as it was last asked to. */
export const whenStill = (act: () => void) => {
  if (goingBack === null) act();
  else void goingBack.then(() => whenStill(act));
};

/** Goes back so many steps, at most to the first, and does the rest from there before anybody is told. */
export const goBackThen = (steps: number, act: () => void) => {
  const possible = Math.min(steps, readStep().depth);
  if (possible === 0) {
    act();
    publish();
    return;
  }
  addressLeft = window.location.hash;
  const arrived = new Promise<void>((resolve) =>
    window.addEventListener("popstate", () => resolve(), { once: true }),
  );
  goingBack = arrived.then(() => {
    goingBack = null;
    act();
    publish();
  });
  window.history.go(-possible);
};

/** Adds a step, or changes the present one. */
export const writeStep = (way: "push" | "replace", openSheets: readonly OpenSheet[], address?: string) => {
  const { depth } = readStep();
  if (way === "push") window.history.pushState({ depth: depth + 1, sheets: openSheets }, "", address);
  else window.history.replaceState({ depth, sheets: openSheets }, "", address);
};

/** Says that every sheet is about to close, before the browser has gone back over them. */
export const expectNoSheet = () => {
  isSheetWanted = false;
};
