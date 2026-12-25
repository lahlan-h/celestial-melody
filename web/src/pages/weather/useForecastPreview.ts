import { useEffect, useState } from "react";

import { send } from "../../api/client";
import { useFollowPanel } from "../../api/status";
import type { ForecastEntry } from "../../api/types";

const PREVIEW_PATH = "/api/display/forecast-preview";
/** The display drops a preview that it has heard nothing of for 20 seconds. */
const REPEAT_MS = 8_000;
/** Two minutes. An entry left chosen on a page that nobody touches would otherwise stay on the display for good. */
const REPEATS = 15;

const isSame = (one: ForecastEntry | null, other: ForecastEntry | null) =>
  JSON.stringify(one) === JSON.stringify(other);

/**
 * Tells the display which entry to preview, one request at a time and always the latest entry. onEnded is called once
 * the display has ended a preview.
 */
const createPreviewer = (onEnded: () => void) => {
  let wanted: ForecastEntry | null = null;
  /** What the display was last told, or null once that was ended. */
  let told: ForecastEntry | null = null;
  let isTelling = false;
  let repeat: ReturnType<typeof setTimeout> | undefined;
  let repeatsLeft = 0;

  const tell = async (entry: ForecastEntry | null) => {
    told = entry;
    try {
      if (entry) await send("PUT", PREVIEW_PATH, entry, { quiet: true });
      else {
        await send("DELETE", PREVIEW_PATH, {}, { quiet: true, keepalive: true });
        onEnded();
      }
    } catch {
      // The page shows the forecast by itself, so there is nothing to say
    }
  };

  const show = async (entry: ForecastEntry | null) => {
    wanted = entry;
    if (isTelling) return;
    clearTimeout(repeat);
    isTelling = true;
    while (!isSame(wanted, told)) await tell(wanted);
    isTelling = false;
    if (wanted) repeat = setTimeout(repeatLast, REPEAT_MS);
  };

  const look = (entry: ForecastEntry | null) => {
    repeatsLeft = REPEATS;
    return show(entry);
  };

  const repeatLast = () => {
    if (repeatsLeft-- === 0) return leave();
    told = null;
    void show(wanted);
  };

  /** Ends the preview at once, because a page that is going away may never hear the answer it is waiting for. */
  const leave = () => {
    wanted = null;
    clearTimeout(repeat);
    if (told) void tell(null);
  };

  return { look, leave };
};

/** Has the panel preview an entry of the forecast for as long as it is looked at. Null is for none. */
export const useForecastPreview = (entry: ForecastEntry | null) => {
  const followPanel = useFollowPanel();
  // Home would otherwise go on speaking of the preview until the next poll
  const [previewer] = useState(() => createPreviewer(() => void (document.hidden || followPanel())));

  useEffect(() => {
    const follow = () => (document.hidden ? previewer.leave() : void previewer.look(entry));
    follow();
    document.addEventListener("visibilitychange", follow);
    window.addEventListener("pagehide", previewer.leave);
    return () => {
      document.removeEventListener("visibilitychange", follow);
      window.removeEventListener("pagehide", previewer.leave);
    };
    // Every answer of the display makes the same entry anew
  }, [previewer, JSON.stringify(entry)]);

  useEffect(() => () => void previewer.look(null), [previewer]);
};
