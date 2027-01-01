import { useMemo, useSyncExternalStore } from "react";

import { expectNoSheet, goBackThen, readAddress, readSheets, subscribeToHistory, whenStill, writeStep } from "./history";

export const PAGES = ["home", "books", "photos", "weather", "settings"] as const;
export type PageName = (typeof PAGES)[number];

export const PAGE_NAMES: Record<PageName, string> = {
  home: "Home",
  books: "Books",
  photos: "Photos",
  weather: "Weather",
  settings: "Settings",
};

export interface Route {
  page: PageName;
  /** What follows the page's name, such as an album's id. */
  detail: string | null;
  /** What follows the detail: a way of working on it that Back leaves again, such as "rearrange". */
  mode: string | null;
  /** What follows a question mark, such as the "linked=1" that a Spotify login comes back with. */
  query: URLSearchParams;
}

/** Reads an address such as "#/settings/spotify?linked=1". An address that names no page is Home. */
export const parseRoute = (hash: string): Route => {
  const [path = "", query = ""] = hash.replace(/^#/, "").split("?");
  const [name, detail, mode] = path.split("/").filter((part) => part !== "");
  const page = PAGES.find((each) => each === name && each !== "home") ?? "home";
  const read = (part: string | undefined) => (page === "home" || part === undefined ? null : decode(part));
  return { page, detail: read(detail), mode: read(mode), query: new URLSearchParams(query) };
};

const decode = (text: string): string | null => {
  try {
    return decodeURIComponent(text);
  } catch {
    return null;
  }
};

/** Writes the address of a page, for a link's href. */
export const toHref = (page: PageName, detail?: string, mode?: string): string =>
  page === "home"
    ? "#/"
    : ["#", page, ...[detail, mode].filter((part) => part !== undefined).map(encodeURIComponent)].join("/");

/** How far in an address is: Home, one of the other pages, an album, a mode. Back leads from each to the one above. */
const measureDepth = (hash: string): number => {
  const { page, detail, mode } = parseRoute(hash);
  if (page === "home") return 0;
  return 1 + (detail === null ? 0 : mode === null ? 1 : 2);
};

const enter = (address: string) => {
  const here = window.location.hash;
  if (here === address) return;
  writeStep(measureDepth(address) > measureDepth(here) ? "push" : "replace", [], address);
};

/**
 * Goes to a page and closes any sheet. Going further in adds a step to the phone's history; going across or out
 * does not, so that Back never leads through pages that were only passed on the way.
 */
export const navigate = (page: PageName, detail?: string, mode?: string) =>
  whenStill(() => {
    const address = toHref(page, detail, mode);
    const stepsOut = Math.max(0, measureDepth(window.location.hash) - measureDepth(address));
    expectNoSheet();
    goBackThen(readSheets().length + stepsOut, () => enter(address));
  });

/** The address as it is now. It changes with the browser's back button as with a link. */
export const useRoute = (): Route => {
  const hash = useSyncExternalStore(subscribeToHistory, readAddress);
  return useMemo(() => parseRoute(hash), [hash]);
};
