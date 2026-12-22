import type { Status } from "../api/types";

export type Trouble = "panel" | "read-only" | "weak-power" | "offline";

/** The most pressing thing that is wrong with the display and stays wrong until somebody sees to it, or null. */
export const findTrouble = ({ storage, device, network, panel }: Status): Trouble | null => {
  if (!panel.connected && !panel.simulated) return "panel";
  if (storage.read_only) return "read-only";
  if ("value" in device.under_voltage && device.under_voltage.value) return "weak-power";
  return network.internet ? null : "offline";
};
