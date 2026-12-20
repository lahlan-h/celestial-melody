import assert from "node:assert/strict";
import { mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { beforeEach, mock, test } from "node:test";

import { deleteConfig, readConfig, updateConfig } from "./config";
import { isUnlocked, savePin, unlock } from "./pin";

// The config is saved relative to where the app runs, so each run of the tests gets a folder of its own
process.chdir(mkdtempSync(join(tmpdir(), "celestial-melody-")));

const LOCKOUT_MS = 60_000;
let dateMs = Date.now();

beforeEach(() => {
  deleteConfig();

  // Each test starts after any lockout the one before it ended in
  dateMs += LOCKOUT_MS;
  mock.restoreAll();
  mock.method(Date, "now", () => dateMs);
});

test("a display with no PIN is not locked", () => {
  assert.equal(isUnlocked(undefined), true);
});

test("a saved PIN locks out a phone until it enters that PIN", async () => {
  await savePin("1234");
  assert.equal(isUnlocked(undefined), false);
  assert.equal(isUnlocked("made-up-session"), false);

  const attempt = await unlock("1234");
  assert.equal(attempt.outcome, "unlocked");
  if (attempt.outcome === "unlocked") assert.equal(isUnlocked(attempt.sessionToken), true);
});

test("the PIN itself is never saved", async () => {
  await savePin("1234");

  assert.ok(!readFileSync("data/config.json", "utf8").includes("1234"));
});

test("the wrong PIN doesn't unlock", async () => {
  await savePin("1234");

  assert.deepEqual(await unlock("4321"), { outcome: "wrong-pin" });
});

test("saving a new PIN locks out phones that entered the old one", async () => {
  await savePin("1234");
  const attempt = await unlock("1234");
  await savePin("5678");

  if (attempt.outcome === "unlocked") assert.equal(isUnlocked(attempt.sessionToken), false);
  assert.deepEqual(await unlock("1234"), { outcome: "wrong-pin" });
});

test("saving the PIN keeps the rest of the config", async () => {
  updateConfig({ spotifyRefreshToken: "refresh-token" });
  await savePin("1234");

  assert.equal(readConfig().spotifyRefreshToken, "refresh-token");
});

test("the fifth guess still unlocks when it is the right PIN", async () => {
  await savePin("1234");
  // Guesses are counted from the last time the right PIN was entered, in whichever test that was
  await unlock("1234");

  for (let wrongPinCount = 0; wrongPinCount < 4; wrongPinCount++) await unlock("0000");

  assert.equal((await unlock("1234")).outcome, "unlocked");
  assert.equal((await unlock("1234")).outcome, "unlocked");
});

test("guesses sent together are counted before any of them is checked", async () => {
  await savePin("1234");

  const attempts = await Promise.all(["0000", "0001", "0002", "0003", "0004", "1234"].map(unlock));

  assert.equal(attempts.at(-1)?.outcome, "locked-out");
});

test("five wrong PINs lock out even the right one", async () => {
  await savePin("1234");

  for (let wrongPinCount = 0; wrongPinCount < 5; wrongPinCount++) await unlock("0000");

  assert.deepEqual(await unlock("1234"), { outcome: "locked-out" });
});
