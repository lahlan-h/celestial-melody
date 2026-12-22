import { expect, test } from "vitest";

import type { Status } from "../../api/types";
import { describeTrouble } from "./trouble";

const WELL = {
  storage: { read_only: false },
  panel: { connected: true, simulated: false },
  thermal: { stage: "normal", brightness_cap_percent: 100 },
  device: { under_voltage: { value: false } },
  network: { online: true },
  updater: { status: { phase: "checking" } },
} as unknown as Status;

const OFFLINE = { network: { online: false } };

test.each([
  [{}, null],
  [{ ...OFFLINE, updater: { status: { phase: "downloading" } } }, "Installing an update"],
  [{ ...OFFLINE, panel: { connected: false, simulated: false } }, "The panel isn't answering"],
  [{ ...OFFLINE, storage: { read_only: true } }, "can't save anything, so its settings can't be changed"],
  [{ ...OFFLINE, device: { under_voltage: { value: true } } }, "power supply is too weak"],
  [OFFLINE, "is offline"],
  [{ thermal: { stage: "dimming", brightness_cap_percent: 40 } }, "stays at 40% or less"],
  [{ panel: { connected: false, simulated: true }, device: { under_voltage: { unavailable: "no" } } }, null],
])("%j", (change, words) => {
  const trouble = describeTrouble({ ...WELL, ...change } as Status);
  if (words === null) expect(trouble).toBeNull();
  else expect(trouble).toContain(words);
});
