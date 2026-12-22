import type { Status } from "../../api/types";
import { findTrouble, type Trouble } from "../../display/trouble";

const SENTENCES: Record<Trouble, string> = {
  panel: "The panel isn't answering. Unplug the display, wait ten seconds and plug it in again.",
  "read-only": "The display can't use its memory card, so it forgets what you change.",
  "weak-power": "The power supply is too weak. Use the display's own, or it may restart.",
  offline: "The display can't reach the internet. Weather and music wait until it can.",
};

/** What is wrong with the display or stands in its way, in one or two short sentences: the most pressing, or null. */
export const describeTrouble = (status: Status): string | null => {
  const { thermal, updater } = status;
  const phase = updater.status?.phase ?? "idle";
  if (phase !== "idle" && phase !== "checking") {
    return "Installing an update. Keep the display plugged in: it restarts by itself.";
  }
  const trouble = findTrouble(status);
  if (trouble) return SENTENCES[trouble];
  if (thermal.stage === "dimming") {
    return `The display is warm, so it stays at ${thermal.brightness_cap_percent}% or less for now.`;
  }
  return null;
};
