import { randomBytes, randomUUID, scryptSync, timingSafeEqual } from "node:crypto";
import { readConfig, updateConfig } from "./config";

const HASH_BYTES = 32;
const SALT_BYTES = 16;

// A 4 digit PIN only has 10,000 guesses in it, so guessing is slowed to 5 a minute
const WRONG_PINS_BEFORE_LOCKOUT = 5;
const LOCKOUT_MS = 60_000;

export type UnlockAttempt =
  | { outcome: "unlocked"; sessionToken: string }
  | { outcome: "wrong-pin" }
  | { outcome: "locked-out" };

// Sessions are forgotten when the display restarts, which only means entering the PIN again
const unlockedSessionTokens = new Set<string>();
let wrongPinCount = 0;
let lockedOutUntil = 0;

const hashPin = (pin: string, salt: Buffer) => scryptSync(pin, salt, HASH_BYTES);

/**
 * Saves the settings PIN chosen during setup, as a hash so the PIN itself is never on the SD card
 */
export function savePin(pin: string): void {
  const salt = randomBytes(SALT_BYTES);
  updateConfig({ settingsPinHash: `${salt.toString("hex")}:${hashPin(pin, salt).toString("hex")}` });

  unlockedSessionTokens.clear();
}

/**
 * Checks a PIN typed into the settings page, and starts a session for the phone that got it right
 */
export function unlock(pin: string): UnlockAttempt {
  if (Date.now() < lockedOutUntil) return { outcome: "locked-out" };

  const { settingsPinHash } = readConfig();
  if (!settingsPinHash) throw new Error("No settings PIN has been saved");

  const [salt, savedHash] = settingsPinHash.split(":").map((hex) => Buffer.from(hex, "hex"));

  if (!timingSafeEqual(hashPin(pin, salt), savedHash)) {
    wrongPinCount++;

    if (wrongPinCount === WRONG_PINS_BEFORE_LOCKOUT) {
      wrongPinCount = 0;
      lockedOutUntil = Date.now() + LOCKOUT_MS;
    }

    return { outcome: "wrong-pin" };
  }

  wrongPinCount = 0;

  const sessionToken = randomUUID();
  unlockedSessionTokens.add(sessionToken);
  return { outcome: "unlocked", sessionToken };
}

/**
 * Returns whether a phone may see and change settings
 */
export function isUnlocked(sessionToken: string | undefined): boolean {
  // Wi-Fi that was set up without the setup page (e.g. by the Raspberry Pi Imager) never asked for a PIN
  const isPinSaved = readConfig().settingsPinHash !== undefined;
  if (!isPinSaved) return true;

  return sessionToken !== undefined && unlockedSessionTokens.has(sessionToken);
}
