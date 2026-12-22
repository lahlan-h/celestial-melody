import { expect, test } from "vitest";

import type { Session } from "./api/types";
import { chooseView, INITIAL_GATE, reduceGate, type GateEvent, type GateState } from "./gate";

const session = (change: Partial<Session> = {}): GateEvent => ({
  type: "session",
  session: { version: "0.4.0", dev: false, setup: "done", locked: false, pin_set: true, ...change },
});
const UNREACHABLE: GateEvent = { type: "unreachable" };
const SENT: GateEvent = { type: "details-sent" };

const after = (...events: GateEvent[]): GateState => events.reduce(reduceGate, INITIAL_GATE);

test.each<[string, GateEvent[], string]>([
  ["nothing has answered yet", [], "connecting"],
  ["the display does not answer", [UNREACHABLE], "unreachable"],
  ["it answers again", [UNREACHABLE, session()], "app"],
  ["it needs setting up", [session({ setup: "needed" })], "setup"],
  ["it needs setting up, which comes before a PIN", [session({ setup: "needed", locked: true })], "setup"],
  ["it wants the PIN", [session({ locked: true })], "locked"],
  ["the PIN was changed on another phone", [session(), session({ locked: true })], "locked"],
  ["it is joining when the page is opened", [session({ setup: "joining" })], "watch"],
  ["the hotspot went with the phone on it", [session({ setup: "needed" }), SENT, UNREACHABLE], "watch"],
  ["the display has not begun with the details", [session({ setup: "needed" }), SENT, session({ setup: "needed" })], "watch"],
  ["joining worked", [session({ setup: "needed" }), SENT, session({ setup: "joining" }), session()], "app"],
  ["it was reset", [session(), { type: "device-reset" }, UNREACHABLE], "reset"],
  ["it was reset and has not begun with it", [session(), { type: "device-reset" }, session()], "reset"],
  ["it answers as before after a reset and a silence", [session(), { type: "device-reset" }, UNREACHABLE, session()], "app"],
  ["it starts setup after a reset", [session(), { type: "device-reset" }, session({ setup: "needed" })], "setup"],
])("when %s", (_, events, view) => {
  expect(chooseView(after(...events))).toBe(view);
});

test("details that did not work bring the form back with the reason, until new ones are sent", () => {
  const failed = after(session({ setup: "needed" }), SENT, UNREACHABLE, session({ setup: "needed" }));
  expect(chooseView(failed)).toBe("setup");
  expect(failed.hasJoinFailed).toBe(true);
  expect(reduceGate(failed, SENT).hasJoinFailed).toBe(false);
});
