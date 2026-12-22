import type { Status } from "../api/types";
import Group from "../components/Group";
import Row from "../components/Row";
import { toHref } from "../router/router";
import { describeSignal, formatBytes, formatDuration, formatReading } from "./format";

const describeStorage = ({ storage }: Status) =>
  // Without a usable data directory the display knows no sizes
  storage.total_bytes === 0
    ? "Not available"
    : `${formatBytes(storage.free_bytes)} free of ${formatBytes(storage.total_bytes)}`;

/** The display's own numbers, on Home and in Settings. */
const DeviceDetails = ({ status }: { status: Status }) => {
  const { network, device, updater } = status;
  const available = updater.status?.available;

  return (
    <>
      <Group title="Connection">
        <Row label="Wi-Fi" value={network.wifi ? network.wifi.ssid : "Not connected"} />
        {network.wifi && (
          <Row label="Signal" value={`${describeSignal(network.wifi.signal_dbm)} (${network.wifi.signal_dbm} dBm)`} />
        )}
        <Row label="Internet" value={network.online ? "✓ Connected" : "Offline"} isGood={network.online} />
        <Row label="Address" value={network.address || "Not available"} />
      </Group>

      <Group title="Device">
        <Row label="Running for" value={formatReading(device.uptime_seconds, formatDuration)} />
        <Row
          label="Processor"
          value={formatReading(device.temperature_celsius, (celsius) => `${Math.round(celsius)} °C`)}
        />
        <Row
          label="Memory"
          value={formatReading(
            device.memory,
            (memory) => `${formatBytes(memory.available_bytes)} free of ${formatBytes(memory.total_bytes)}`,
          )}
        />
        <Row label="Storage" value={describeStorage(status)} />
        <Row label="Version" value={`v${status.version}`} />
        {available && (
          <Row
            label="Update available"
            detail={`v${available.version} is ready to install`}
            href={toHref("settings", "software")}
          />
        )}
      </Group>
    </>
  );
};

export default DeviceDetails;
