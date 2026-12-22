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
    sentence: "The display can't save anything.",
    advice: "It can't write to its memory card, so its settings can't be changed.",
  },
  "weak-power": {
    sentence: "The display's power supply is too weak.",
    advice: "Use its own power supply and cable, or it may restart without warning.",
  },
  offline: {
    sentence: "Everything works, but the display has no internet.",
    advice: "Weather and music wait until it is back.",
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
  if (weather?.stale) return { sentence: "Everything works, but the weather is old." };
  return { sentence: "Everything is working." };
};
