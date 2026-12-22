import { useMemo, useSyncExternalStore } from "react";

import { notifyError } from "../messages";
import { send, toApiError } from "./client";
import { useFollowPanel } from "./status";
import type { Settings, SettingsPatch } from "./types";
import { setResource, useResource, type Resource } from "./useResource";

const SETTINGS_PATH = "/api/settings";
const SETTINGS_POLL_MS = 5_000;

// Changes the display has not answered yet, oldest first. What is shown is what the display last said with
// these on top, so a refused change disappears without taking a later one with it.
let unanswered: readonly SettingsPatch[] = [];
const listeners = new Set<() => void>();
// One at a time, so that the answers come back in the order the changes were made
let queue: Promise<unknown> = Promise.resolve();

const setUnanswered = (patches: readonly SettingsPatch[]) => {
  unanswered = patches;
  listeners.forEach((listener) => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

const isGroup = (value: unknown): value is object =>
  typeof value === "object" && value !== null && !Array.isArray(value);

/** Applies a patch the way the display does: groups are merged, everything inside them is replaced whole. */
export const applyPatch = (settings: Settings, patch: SettingsPatch): Settings => {
  const patched: Record<string, unknown> = { ...settings };
  for (const [name, value] of Object.entries(patch)) {
    patched[name] = isGroup(value) ? { ...(patched[name] as object), ...value } : value;
  }
  if (patch.schedule?.was) {
    const { was: _, ...schedule } = patched.schedule as NonNullable<SettingsPatch["schedule"]>;
    patched.schedule = schedule;
  }
  return patched as unknown as Settings;
};

const sendPatch = (patch: SettingsPatch): Promise<void> => {
  setUnanswered([...unanswered, patch]);

  const answer = queue.then(async () => {
    try {
      setResource(SETTINGS_PATH, await send<Settings>("PATCH", SETTINGS_PATH, patch));
    } finally {
      setUnanswered(unanswered.filter((each) => each !== patch));
    }
  });
  // The next change is sent whether or not this one was taken
  queue = answer.catch(() => {});
  return answer;
};

interface SettingsResource extends Omit<Resource<Settings>, "change"> {
  /** The settings as the display last gave them, without the changes that it has yet to answer. */
  answered: Settings | undefined;
  /**
   * Shows the change at once and sends it. A refused change goes back to what it was, with a message saying
   * why. Resolves to whether the display took it.
   */
  change: (patch: SettingsPatch) => Promise<boolean>;
  /** As change, but a refusal is thrown: for a dialog, which says why itself and keeps what was typed. */
  save: (patch: SettingsPatch) => Promise<void>;
}

/**
 * Keeps the settings as the display has them, which another phone and the display itself change too. Once for the
 * whole dashboard: the pages and sheets read them with useSettings.
 */
export const useSettingsPoll = () => void useResource<Settings>(SETTINGS_PATH, { pollMs: SETTINGS_POLL_MS });

export const useSettings = (): SettingsResource => {
  const { data: confirmed, error, isRefreshing, refresh } = useResource<Settings>(SETTINGS_PATH);
  const patches = useSyncExternalStore(subscribe, () => unanswered);
  const followPanel = useFollowPanel();

  const data = useMemo(() => confirmed && patches.reduce(applyPatch, confirmed), [confirmed, patches]);

  const save = async (patch: SettingsPatch) => {
    await sendPatch(patch);
    // What is showing, and why, follows the settings
    void followPanel();
  };

  const change = async (patch: SettingsPatch) => {
    try {
      await save(patch);
      return true;
    } catch (error) {
      notifyError(toApiError(error));
      // A display whose memory card has failed shows some changes all the same
      await Promise.all([refresh(), followPanel()]);
      return false;
    }
  };

  return { data, answered: confirmed, error, isRefreshing, refresh, change, save };
};
