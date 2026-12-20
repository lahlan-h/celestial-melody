import { randomBytes, randomUUID, scrypt, timingSafeEqual } from "node:crypto";
import { promisify } from "node:util";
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
let pinsTriedSinceLastUnlock = 0;
let lockedOutUntil = 0;

// Hashing takes about 200 ms on the Pi. Done on the main thread it froze the picture for that long
const scryptOffTheMainThread = promisify<string, Buffer, number, Buffer>(scrypt);

const hashPin = (pin: string, salt: Buffer) => scryptOffTheMainThread(pin, salt, HASH_BYTES);

/**
 * Saves the settings PIN chosen during setup, as a hash so the PIN itself is never on the SD card
 */
export async function savePin(pin: string): Promise<void> {
  const salt = randomBytes(SALT_BYTES);
  const hash = await hashPin(pin, salt);
  updateConfig({ settingsPinHash: `${salt.toString("hex")}:${hash.toString("hex")}` });

  unlockedSessionTokens.clear();
}

/**
 * Checks a PIN typed into the settings page, and starts a session for the phone that got it right
 */
export async function unlock(pin: string): Promise<UnlockAttempt> {
  if (Date.now() < lockedOutUntil) return { outcome: "locked-out" };

  const { settingsPinHash } = readConfig();
  if (!settingsPinHash) throw new Error("No settings PIN has been saved");

  const [salt, savedHash] = settingsPinHash.split(":").map((hex) => Buffer.from(hex, "hex"));

  // Counted before the PIN is checked rather than after. The check takes a moment, and guesses sent together
  // would otherwise all be let in before any of them had been counted
  pinsTriedSinceLastUnlock++;

  if (pinsTriedSinceLastUnlock === WRONG_PINS_BEFORE_LOCKOUT) {
    pinsTriedSinceLastUnlock = 0;
    lockedOutUntil = Date.now() + LOCKOUT_MS;
  }

  const isRightPin = timingSafeEqual(await hashPin(pin, salt), savedHash);
  if (!isRightPin) return { outcome: "wrong-pin" };

  pinsTriedSinceLastUnlock = 0;
  lockedOutUntil = 0;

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
