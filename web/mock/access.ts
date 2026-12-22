import type { Session } from "../src/api/types.ts";
import { json, Refusal, type MockRequest, type Route } from "./http.ts";
import type { Scenario } from "./scenarios.ts";
import { updaterStatus } from "./settings.ts";
import type { World } from "./world.ts";

const JOIN_MS = 3_000;
const LOCKOUT_MINUTES = [1, 10, 60];
const MAX_WRONG_PINS = 5;
const SESSION_COOKIE = "celestial_session=mock";

export interface AccessWorld {
  setup: "needed" | "done";
  joiningUntil: number;
  willJoinFail: boolean;
  pin: string | null;
  /** The PIN sent with the Wi-Fi details, which counts once they have worked. */
  chosenPin: string;
  /** Only the "locked" scenario locks: in the others the PIN would be in the way. */
  isGuarded: boolean;
  wrongPins: number;
  lockedOutUntil: number;
}

export const createAccess = (scenario: Scenario): AccessWorld => ({
  setup: scenario.setup ?? "done",
  joiningUntil: 0,
  willJoinFail: false,
  pin: scenario.isFresh || scenario.setup ? null : "1234",
  chosenPin: "",
  isGuarded: scenario.isLocked ?? false,
  wrongPins: 0,
  lockedOutUntil: 0,
});

const readSetup = ({ access }: World): Session["setup"] => {
  if (access.joiningUntil === 0) return access.setup;
  if (Date.now() < access.joiningUntil) return "joining";
  access.joiningUntil = 0;
  access.setup = access.willJoinFail ? "needed" : "done";
  if (!access.willJoinFail) access.pin = access.chosenPin;
  return access.setup;
};

/** While the display is being set up everything is locked. */
export const isLocked = (world: World, cookie: string): boolean =>
  readSetup(world) !== "done" || (world.access.isGuarded && !cookie.includes(SESSION_COOKIE));

/** The addresses that answer a phone that has not entered the PIN. */
export const OPEN_PATHS = ["/api/session", "/api/unlock", "/api/setup/wifi", "/api/spotify/callback"];

/** Refuses a PIN that is not the display's, and all of them for a while after too many. */
const checkPin = ({ access }: World, entered: unknown) => {
  const left = Math.ceil((access.lockedOutUntil - Date.now()) / 1_000);
  if (left > 0) {
    const wait = left > 60 ? `${Math.ceil(left / 60)} minutes` : "a minute";
    throw new Refusal(429, `Too many wrong PINs. Wait ${wait}, then try again.`, { retry_after_seconds: left });
  }
  if (entered !== access.pin) {
    if (++access.wrongPins % MAX_WRONG_PINS === 0) {
      const minutes = LOCKOUT_MINUTES[access.wrongPins / MAX_WRONG_PINS - 1] ?? LOCKOUT_MINUTES.at(-1)!;
      access.lockedOutUntil = Date.now() + minutes * 60_000;
    }
    throw new Refusal(401, "That PIN isn't right. Try again.");
  }
  access.wrongPins = 0;
};

const submitWifi = ({ world, body }: MockRequest) => {
  const { access } = world;
  if (readSetup(world) !== "needed") throw new Refusal(409, "The display is already set up.");
  if (typeof body.ssid !== "string" || body.ssid === "") throw new Refusal(400, "Enter the Wi-Fi's name.");
  if (!/^\d{4}$/.test(String(body.pin))) throw new Refusal(400, "The PIN is four digits.");
  access.chosenPin = String(body.pin);
  access.willJoinFail = body.password === "wrong";
  access.joiningUntil = Date.now() + JOIN_MS;
  return {};
};

export const accessRoutes: Route[] = [
  json("GET", "/api/session", ({ world, cookie }): Session => ({
    version: updaterStatus(world).version,
    dev: true,
    setup: readSetup(world),
    locked: isLocked(world, cookie),
    pin_set: world.access.pin !== null,
  })),
  json("POST", "/api/setup/wifi", submitWifi, 202),
  {
    method: "POST",
    path: "/api/unlock",
    answer: (request) => {
      checkPin(request.world, request.body.pin);
      return { status: 200, headers: { "Set-Cookie": `${SESSION_COOKIE}; Path=/; HttpOnly; SameSite=Lax` }, body: {} };
    },
  },
  json("PUT", "/api/pin", ({ world, body }) => {
    const { access } = world;
    if (access.pin !== null) checkPin(world, body.current);
    if (!/^\d{4}$/.test(String(body.new))) throw new Refusal(400, "The PIN is four digits.");
    access.pin = String(body.new);
    return {};
  }),
  json("DELETE", "/api/pin", ({ world, body }) => {
    const { access } = world;
    if (access.pin !== null) checkPin(world, body.current);
    access.pin = null;
    access.isGuarded = false;
    return {};
  }),
];
