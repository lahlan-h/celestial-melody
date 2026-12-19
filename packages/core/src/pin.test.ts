import assert from "node:assert/strict";
import { mkdtempSync, readFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { beforeEach, test } from "node:test";

import { deleteConfig, readConfig, updateConfig } from "./config";
import { isUnlocked, savePin, unlock } from "./pin";

// The config is saved relative to where the app runs, so each run of the tests gets a folder of its own
process.chdir(mkdtempSync(join(tmpdir(), "celestial-melody-")));

beforeEach(() => deleteConfig());

test("a display with no PIN is not locked", () => {
  assert.equal(isUnlocked(undefined), true);
});

test("a saved PIN locks out a phone until it enters that PIN", () => {
  savePin("1234");
  assert.equal(isUnlocked(undefined), false);
  assert.equal(isUnlocked("made-up-session"), false);

  const attempt = unlock("1234");
  assert.equal(attempt.outcome, "unlocked");
  if (attempt.outcome === "unlocked") assert.equal(isUnlocked(attempt.sessionToken), true);
});

test("the PIN itself is never saved", () => {
  savePin("1234");

  assert.ok(!readFileSync("data/config.json", "utf8").includes("1234"));
});

test("the wrong PIN doesn't unlock", () => {
  savePin("1234");

  assert.deepEqual(unlock("4321"), { outcome: "wrong-pin" });
});

test("saving a new PIN locks out phones that entered the old one", () => {
  savePin("1234");
  const attempt = unlock("1234");
  savePin("5678");

  if (attempt.outcome === "unlocked") assert.equal(isUnlocked(attempt.sessionToken), false);
  assert.deepEqual(unlock("1234"), { outcome: "wrong-pin" });
});

test("saving the PIN keeps the rest of the config", () => {
  updateConfig({ spotifyRefreshToken: "refresh-token" });
  savePin("1234");

  assert.equal(readConfig().spotifyRefreshToken, "refresh-token");
});

// Last, as the lockout it ends in outlives the test
test("five wrong PINs lock out even the right one", () => {
  savePin("1234");

  for (let wrongPinCount = 0; wrongPinCount < 5; wrongPinCount++) unlock("0000");

  assert.deepEqual(unlock("1234"), { outcome: "locked-out" });
});
