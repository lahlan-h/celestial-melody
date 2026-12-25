import type { Status, Weather } from "../../api/types";
import { findTrouble, type Trouble } from "../../display/trouble";

export interface Health {
  sentence: string;
  /** What to do about it, or what follows from it. */
  advice?: string;
}

const TROUBLES: Record<Trouble, Health> = {
  panel: {
    sentence: "The panel isn't answering.",
    advice: "Unplug the display, wait ten seconds and plug it in again.",
  },
  "read-only": {
    sentence: "The display can't use its memory card.",
    advice: "So it can't keep what you change.",
  },
  "weak-power": {
    sentence: "The display's power supply is too weak.",
    advice: "Use its own power supply and cable, or it may restart without warning.",
  },
  offline: {
    sentence: "Everything works, but the display has no internet.",
    advice: "It is on your Wi-Fi, but nothing answers beyond it. Weather and music wait until something does.",
  },
};

/** Says how the display is: the most pressing thing that is wrong with it, and usually that nothing is. */
export const describeHealth = (status: Status, weather: Pick<Weather, "stale"> | undefined): Health => {
  if (status.thermal.panel_off) {
    return { sentence: "The display is cooling down.", advice: "It got too warm. It comes back by itself." };
  }
  const trouble = findTrouble(status);
  if (trouble) return TROUBLES[trouble];
  if (!status.time.synced) {
    return {
      sentence: "Everything works, but the clock isn't set yet.",
      advice: "The display sets it from the internet. Until then it shows dashes for the time.",
    };
  }
  if (status.thermal.stage === "dimming") {
    return {
      sentence: "Everything works, but the display is warm.",
      advice: `It stays at ${status.thermal.brightness_cap_percent}% brightness or less until it has cooled down.`,
    };
  }
  if (weather?.stale) return { sentence: "Everything works, but the weather is old." };
  return { sentence: "Everything is working." };
};
