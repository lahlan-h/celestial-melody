import assert from "node:assert/strict";
import { mkdtempSync } from "node:fs";
import { createServer } from "node:http";
import type { AddressInfo } from "node:net";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, mock, test } from "node:test";

import { deleteConfig, readConfig, updateConfig } from "./config";
import { SOFTWARE_VERSION, SoftwareUpdater } from "./software-update";

// The config is saved relative to where the app runs, so each run of the tests gets a folder of its own
process.chdir(mkdtempSync(join(tmpdir(), "celestial-melody-")));

const API_TOKEN = "test-token";
const NOTHING_UPDATED = { summary: { scanned: 1, updated: 0, failed: 0 } };

interface Answer {
  status: number;
  body?: object;
}

let stopWatchtower = () => {};

/**
 * Starts a stand-in for Watchtower that gives each request the next of the given answers, and leaves a
 * request unanswered once they run out, as Watchtower does while it is still updating
 */
const startWatchtower = async (answers: Answer[]) => {
  const requests: string[] = [];

  const server = createServer((request, response) => {
    requests.push(`${request.method} ${request.url} ${request.headers.authorization}`);

    const answer = answers.shift();
    if (answer) response.writeHead(answer.status).end(JSON.stringify(answer.body ?? {}));
  });

  await new Promise<void>((resolve) => server.listen(0, "127.0.0.1", resolve));
  stopWatchtower = () => {
    server.closeAllConnections();
    server.close();
  };

  const { port } = server.address() as AddressInfo;
  return { softwareUpdater: new SoftwareUpdater(`http://127.0.0.1:${port}`, API_TOKEN), requests };
};

const nextTurnOfTheEventLoop = () => new Promise((resolve) => setImmediate(resolve));

beforeEach(() => deleteConfig());

afterEach(() => {
  stopWatchtower();
  mock.timers.reset();
});

test("an update is available when Watchtower finds a newer image", async () => {
  const { softwareUpdater, requests } = await startWatchtower([
    { status: 200, body: { containers: [{ update_available: true }] } },
  ]);

  assert.equal(await softwareUpdater.isUpdateAvailable(), true);
  assert.deepEqual(requests, [`POST /v1/check Bearer ${API_TOKEN}`]);
});

test("checking for an update is an error when Watchtower couldn't reach the registry", async () => {
  const { softwareUpdater } = await startWatchtower([
    { status: 200, body: { containers: [{ update_available: false, error: "registry unreachable" }] } },
  ]);

  await assert.rejects(softwareUpdater.isUpdateAvailable(), /registry unreachable/);
});

test("checking for an update is an error when Watchtower turns the request away", async () => {
  const { softwareUpdater } = await startWatchtower([{ status: 401 }]);

  await assert.rejects(softwareUpdater.isUpdateAvailable(), /401/);
});

test("an install is under way until Watchtower answers, and has failed if Watchtower goes away", async () => {
  const { softwareUpdater, requests } = await startWatchtower([]);
  assert.equal(softwareUpdater.getInstallState(), "not-installing");

  const install = softwareUpdater.install();
  while (requests.length === 0) await nextTurnOfTheEventLoop();

  assert.deepEqual(requests, [`POST /v1/update Bearer ${API_TOKEN}`]);
  assert.equal(softwareUpdater.getInstallState(), "installing");
  assert.equal(readConfig().softwareVersionBeforeUpdate, SOFTWARE_VERSION);

  stopWatchtower();

  await assert.rejects(install);
  assert.equal(softwareUpdater.getInstallState(), "failed");
  assert.equal(readConfig().softwareVersionBeforeUpdate, undefined);
});

test("an install has failed when Watchtower answers without having updated the display", async () => {
  const { softwareUpdater } = await startWatchtower([{ status: 200, body: NOTHING_UPDATED }]);

  await assert.rejects(softwareUpdater.install(), /didn't update the display: 200 .*"updated":0/);
  assert.equal(softwareUpdater.getInstallState(), "failed");
  assert.equal(readConfig().softwareVersionBeforeUpdate, undefined);
});

test("an install waits out an update that is already running, then asks again", async () => {
  mock.timers.enable({ apis: ["setTimeout"] });
  const { softwareUpdater, requests } = await startWatchtower([
    { status: 429, body: { error: "another update is already running" } },
    { status: 200, body: NOTHING_UPDATED },
  ]);

  const install = softwareUpdater.install();
  install.catch(() => {});

  while (requests.length === 0) await nextTurnOfTheEventLoop();
  mock.timers.tick(29_000);
  for (let turn = 0; turn < 20; turn++) await nextTurnOfTheEventLoop();
  assert.equal(requests.length, 1);
  assert.equal(softwareUpdater.getInstallState(), "installing");

  while (requests.length === 1) {
    mock.timers.tick(1_000);
    await nextTurnOfTheEventLoop();
  }

  await assert.rejects(install, /didn't update the display/);
});

test("a display that comes back up on a newer version was updated", () => {
  updateConfig({ softwareVersionBeforeUpdate: "0.0.1" });
  assert.notEqual(SOFTWARE_VERSION, "0.0.1");

  const softwareUpdater = new SoftwareUpdater("http://127.0.0.1:1", API_TOKEN);

  assert.equal(softwareUpdater.getInstallState(), "installed");
  assert.equal(readConfig().softwareVersionBeforeUpdate, undefined);
});

test("a display that comes back up on the version it was updating from wasn't updated", () => {
  updateConfig({ softwareVersionBeforeUpdate: SOFTWARE_VERSION });

  const softwareUpdater = new SoftwareUpdater("http://127.0.0.1:1", API_TOKEN);

  assert.equal(softwareUpdater.getInstallState(), "failed");
  assert.equal(readConfig().softwareVersionBeforeUpdate, undefined);
});

test("a display that wasn't updating has nothing to report", () => {
  const softwareUpdater = new SoftwareUpdater("http://127.0.0.1:1", API_TOKEN);

  assert.equal(softwareUpdater.getInstallState(), "not-installing");
});
