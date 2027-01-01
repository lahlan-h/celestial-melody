import type { Settings, Status } from "../../api/types";
import { findTrouble, type Trouble } from "../../display/trouble";

type ShownSettings = Pick<Settings, "schedule" | "forest" | "garden" | "photos">;

const SENTENCES: Record<Trouble, string> = {
  panel: "The panel isn't answering. Unplug the display, wait ten seconds and plug it in again.",
  "read-only": "The display can't use its memory card, so it can't keep what you change.",
  "weak-power": "The power supply is too weak. Use the display's own, or it may restart.",
  offline: "The display can't reach the internet. Weather and music wait until it can.",
};

/** What follows from a clock that isn't set, where something does that can be noticed. */
const describeEffect = ({ display }: Status, { schedule, forest, garden, photos }: ShownSettings): string => {
  if (schedule.enabled) return ", so the display doesn't follow its schedule";
  const screen = display.between || display.showing;
  const hasTime =
    screen === "planets" ||
    (screen === "forest" && forest.clock_shown) ||
    (screen === "garden" && garden.clock_shown) ||
    (screen === "photos" && photos.overlay !== "none");
  return hasTime ? ", so the display shows dashes for the time" : "";
};

/** What is wrong with the display or stands in its way, in one or two short sentences: the most pressing, or null. */
export const describeTrouble = (status: Status, settings: ShownSettings): string | null => {
  const { thermal, updater, time } = status;
  const phase = updater.status?.phase ?? "idle";
  if (phase === "reverting") return "Going back to the version before. Keep the display plugged in: it restarts by itself.";
  if (phase !== "idle" && phase !== "checking") {
    return "Installing an update. Keep the display plugged in: it restarts by itself.";
  }
  const trouble = findTrouble(status);
  // The clock comes from the internet, so of the two it is the clock that explains the most
  if (!time.synced && (trouble === null || trouble === "offline")) {
    return `The clock isn't set yet${describeEffect(status, settings)}. It sets itself from the internet.`;
  }
  if (trouble) return SENTENCES[trouble];
  if (thermal.stage === "dimming") {
    return `The display is warm, so it stays at ${thermal.brightness_cap_percent}% or less for now.`;
  }
  return null;
};
