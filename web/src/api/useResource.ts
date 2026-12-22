import { useCallback, useEffect, useRef, useState, useSyncExternalStore } from "react";

import { get, toApiError, type ApiError } from "./client";

interface Entry {
  data: unknown;
  error: ApiError | null;
  /** Counts what was put here, so that an answer asked for before a change does not undo it. */
  revision: number;
}

const NOTHING: Entry = { data: undefined, error: null, revision: 0 };

// What each address last answered. A page that is opened again shows it at once and refreshes behind it.
const entries = new Map<string, Entry>();
const listeners = new Set<() => void>();

const readEntry = (path: string) => entries.get(path) ?? NOTHING;

const writeEntry = (path: string, change: Partial<Omit<Entry, "revision">>) => {
  const entry = readEntry(path);
  entries.set(path, { ...entry, ...change, revision: entry.revision + 1 });
  listeners.forEach((listener) => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

/** Replaces what is known of an address, for a change whose answer says how things now are. */
export const setResource = <T>(path: string, data: T) => writeEntry(path, { data, error: null });

/** Forgets everything, for a phone that has been locked out. */
export const clearResources = () => {
  entries.clear();
  listeners.forEach((listener) => listener());
};

export interface Resource<T> {
  /** Undefined until the first answer. */
  data: T | undefined;
  /** Why the last request failed. With data as well, the data is stale: show both. */
  error: ApiError | null;
  isRefreshing: boolean;
  refresh: () => Promise<void>;
  /** Shows a change before the display has answered it. Returns the way back, for when it is refused. */
  change: (update: (data: T) => T) => () => void;
}

interface ResourceOptions {
  /** Asks again this long after each answer, while the page can be seen. */
  pollMs?: number;
}

/** Loads an address of the API and keeps it. Pass null for nothing to load yet. */
export const useResource = <T>(path: string | null, { pollMs }: ResourceOptions = {}): Resource<T> => {
  const key = path ?? "";
  const entry = useSyncExternalStore(subscribe, () => readEntry(key));
  const [isRefreshing, setIsRefreshing] = useState(false);
  const underWay = useRef<AbortController | null>(null);

  const refresh = useCallback(async () => {
    if (key === "") return;
    underWay.current?.abort();
    const controller = new AbortController();
    underWay.current = controller;
    const { revision } = readEntry(key);
    setIsRefreshing(true);
    try {
      const data = await get<T>(key, { signal: controller.signal });
      if (readEntry(key).revision === revision) writeEntry(key, { data, error: null });
    } catch (error) {
      if (controller.signal.aborted) return;
      writeEntry(key, { error: toApiError(error) });
    } finally {
      if (underWay.current === controller) setIsRefreshing(false);
    }
  }, [key]);

  useEffect(() => {
    let timer: ReturnType<typeof setTimeout> | undefined;
    let latestRound = 0;

    const load = async () => {
      clearTimeout(timer);
      const round = ++latestRound;
      await refresh();
      // Each wait starts at the answer, so a slow display is never asked twice at once
      if (pollMs !== undefined && round === latestRound && !document.hidden) timer = setTimeout(load, pollMs);
    };
    const onVisibilityChange = () => {
      clearTimeout(timer);
      if (!document.hidden) void load();
    };

    void load();
    document.addEventListener("visibilitychange", onVisibilityChange);
    return () => {
      latestRound = 0;
      clearTimeout(timer);
      underWay.current?.abort();
      document.removeEventListener("visibilitychange", onVisibilityChange);
    };
  }, [refresh, pollMs]);

  const change = useCallback(
    (update: (data: T) => T) => {
      const before = readEntry(key).data as T | undefined;
      if (before === undefined) return () => {};
      const after = update(before);
      writeEntry(key, { data: after });
      return () => {
        // Something newer than this change is not undone with it
        if (readEntry(key).data === after) writeEntry(key, { data: before });
        else void refresh();
      };
    },
    [key, refresh],
  );

  return { data: entry.data as T | undefined, error: entry.error, isRefreshing, refresh, change };
};
