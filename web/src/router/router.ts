import { useSyncExternalStore } from "react";

export const PAGES = ["home", "photos", "weather", "settings"] as const;
export type PageName = (typeof PAGES)[number];

export interface Route {
  page: PageName;
  /** What follows the page's name: an album's id or a section of the settings. */
  detail: string | null;
  /** What follows a question mark, such as the "linked=1" that a Spotify login comes back with. */
  query: URLSearchParams;
}

/** Reads an address such as "#/settings/spotify?linked=1". An address that names no page is Home. */
export const parseRoute = (hash: string): Route => {
  const [path = "", query = ""] = hash.replace(/^#/, "").split("?");
  const [name, detail] = path.split("/").filter((part) => part !== "");
  const page = PAGES.find((each) => each === name && each !== "home") ?? "home";
  return {
    page,
    detail: page === "home" || detail === undefined ? null : decode(detail),
    query: new URLSearchParams(query),
  };
};

const decode = (text: string): string | null => {
  try {
    return decodeURIComponent(text);
  } catch {
    return null;
  }
};

/** Writes the address of a page, for a link's href. */
export const toHref = (page: PageName, detail?: string): string =>
  page === "home" ? "#/" : detail === undefined ? `#/${page}` : `#/${page}/${encodeURIComponent(detail)}`;

/** Goes to a page from code. A control that goes somewhere is a link: give it an href instead. */
export const navigate = (page: PageName, detail?: string) => {
  window.location.hash = toHref(page, detail);
};

const subscribe = (listener: () => void) => {
  window.addEventListener("hashchange", listener);
  return () => window.removeEventListener("hashchange", listener);
};

/** The address as it is now. It changes with the browser's back button as with a link. */
export const useRoute = (): Route => {
  const hash = useSyncExternalStore(subscribe, () => window.location.hash);
  return parseRoute(hash);
};
