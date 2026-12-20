import assert from "node:assert/strict";
import { afterEach, mock, test } from "node:test";

import { installSoftwareUpdate, isSoftwareUpdateAvailable } from "./software-update";

const answerAsWatchtower = (status: number, body?: object) =>
  mock.method(globalThis, "fetch", async () => new Response(body && JSON.stringify(body), { status }));

afterEach(() => mock.restoreAll());

test("installing asks Watchtower to update without waiting for it to finish", async () => {
  const watchtower = answerAsWatchtower(202);

  await installSoftwareUpdate();

  assert.equal(watchtower.mock.calls[0].arguments[0], "http://127.0.0.1:8080/v1/update?async=true");
});

test("installing again while an update is running isn't an error", async () => {
  answerAsWatchtower(429, { error: "another update is already running" });

  await installSoftwareUpdate();
});

test("installing is an error when Watchtower turns the request away", async () => {
  answerAsWatchtower(401);

  await assert.rejects(installSoftwareUpdate(), /401/);
});

test("an update is available when Watchtower finds a newer image", async () => {
  answerAsWatchtower(200, { containers: [{ update_available: true }] });

  assert.equal(await isSoftwareUpdateAvailable(), true);
});

test("checking for an update is an error when Watchtower couldn't reach the registry", async () => {
  answerAsWatchtower(200, { containers: [{ update_available: false, error: "registry unreachable" }] });

  await assert.rejects(isSoftwareUpdateAvailable(), /registry unreachable/);
});
