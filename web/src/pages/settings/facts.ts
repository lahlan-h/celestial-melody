import type { Status } from "../../api/types";
import { describeSignal, formatBytes, formatCount, formatDuration, formatReading } from "../../display/format";
import { findStorageTrouble } from "../../display/storage";

export interface Fact {
  name: string;
  value: string;
  isWarning?: boolean;
}

const STAGE_WORDS: Record<Status["thermal"]["stage"], string> = {
  normal: ", normal",
  dimming: ", warm, so it is dimmed",
  off: ", too warm",
  unknown: "",
};

/** The display's own numbers, in words. */
export const listFacts = ({ network, storage, thermal, device, time, version }: Status): Fact[] => {
  const { wifi } = network;
  // Without a usable data directory the display knows no sizes
  const isSizeKnown = storage.total_bytes > 0;

  return [
    {
      name: "Wi-Fi",
      value: wifi ? `${wifi.ssid}, ${describeSignal(wifi.signal_dbm).toLowerCase()}` : "Not connected",
    },
    ...(network.internet ? [] : [{ name: "Internet", value: "Not reachable", isWarning: true }]),
    { name: "Address", value: network.address || "Not available" },
    { name: "Time zone", value: time.zone.replaceAll("_", " ") },
    { name: "Running for", value: formatReading(device.uptime_seconds, formatDuration) },
    {
      name: "Processor",
      value: formatReading(
        device.temperature_celsius,
        (celsius) => `${Math.round(celsius)}°C${STAGE_WORDS[thermal.stage]}`,
      ),
      isWarning: thermal.stage === "off" || thermal.stage === "dimming",
    },
    {
      name: "Memory",
      value: formatReading(
        device.memory,
        ({ total_bytes: total, available_bytes: available }) =>
          `${formatBytes(total - available)} of ${formatBytes(total)} used`,
      ),
    },
    { name: "Photos", value: formatCount(storage.photo_count, "photo") },
    {
      name: "Free space",
      value: isSizeKnown ? formatBytes(storage.free_bytes) : "Not available",
      isWarning: findStorageTrouble(storage) === "full",
    },
    { name: "Version", value: version },
  ];
};
