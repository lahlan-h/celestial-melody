import { expect, test } from "vitest";

import type { Status } from "../../api/types";
import { listFacts } from "./facts";

const MB = 1024 ** 2;
const STATUS = {
  version: "0.4.0",
  time: { zone: "America/New_York" },
  network: { online: true, internet: true, address: "192.168.1.20", wifi: { ssid: "The Observatory", signal_dbm: -50 } },
  storage: { total_bytes: 32_000 * MB, free_bytes: 25_000 * MB, photo_count: 1 },
  thermal: { stage: "normal" },
  device: { temperature_celsius: { value: 48.4 }, uptime_seconds: { value: 90_000 }, memory: { unavailable: "no" } },
} as unknown as Status;

const find = (change: object, name: string) =>
  listFacts({ ...STATUS, ...change } as Status).find((fact) => fact.name === name);

test("a healthy display warns of nothing and has no line about the internet", () => {
  expect(listFacts(STATUS).filter(({ isWarning }) => isWarning)).toEqual([]);
  expect(find({}, "Internet")).toBeUndefined();
  expect(find({}, "Processor")!.value).toBe("48°C, normal");
  expect(find({}, "Time zone")!.value).toBe("America/New York");
  expect(find({}, "Photos")!.value).toBe("1 photo");
});

test.each([
  ["Internet", { network: { ...STATUS.network, internet: false } }, "Not reachable"],
  ["Processor", { thermal: { stage: "off" } }, "48°C, too warm"],
  ["Processor", { thermal: { stage: "dimming" } }, "48°C, warm, so it is dimmed"],
])("%s is a warning when something is wrong with it", (name, change, value) => {
  expect(find(change, name)).toEqual({ name, value, isWarning: true });
});

test("little free space is a warning, but a size nobody knows is not", () => {
  const { storage } = STATUS;
  expect(find({ storage: { ...storage, free_bytes: 140 * MB } }, "Free space")!.isWarning).toBe(true);
  expect(find({ storage: { ...storage, total_bytes: 0, free_bytes: 0 } }, "Free space")).toEqual({
    name: "Free space",
    value: "Not available",
    isWarning: false,
  });
});
