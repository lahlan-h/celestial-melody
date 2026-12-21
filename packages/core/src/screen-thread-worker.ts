import { parentPort } from "node:worker_threads";

import { animations, drawQR, drawRecord, drawStatusIndicator } from "@celestial-melody/display";
import type { Display, Scene } from "@celestial-melody/display";
import { env } from "./env";
import { Screen } from "./screen";
import { READY } from "./screen-thread-messages";
import type { Record, SceneDescription, ScreenRequest } from "./screen-thread-messages";

if (!parentPort) throw new Error("screen-thread-worker.ts is the drawing thread, started by ScreenThread");
const mainThread = parentPort;

const RECORD_RADIANS_PER_MS = (env.RECORD_REVOLUTIONS_PER_MINUTE * 2 * Math.PI) / 60_000;

const display: Display = env.MATRIX_MIMIC
  ? { show: (frame) => mainThread.postMessage(frame) }
  : new (await import("@celestial-melody/ada5407")).default();

const screen = new Screen(display);

let record: Record = { albumArt: undefined, isSpinning: false };

// Joining the Wi-Fi can outlast the startup animation. The logo with the boot's blinking dot says the
// display is still starting rather than stuck, until the next scene takes its place
const stillStarting: Scene = {
  drawFrame(elapsedMs) {
    return drawStatusIndicator(animations.resting.drawFrame(elapsedMs), "starting", elapsedMs);
  },
};

/**
 * Spins the record's album art while it is playing, and rests on the logo when there is none
 */
const createRecordScene = (): Scene => {
  let rotationRadians = 0;
  let lastDrawnAtElapsedMs = 0;

  return {
    drawFrame(elapsedMs) {
      // Turned by the time that has passed rather than by a set amount a frame, so a late frame shows the
      // record where it should be by then instead of slowing it down
      if (record.isSpinning) rotationRadians += RECORD_RADIANS_PER_MS * (elapsedMs - lastDrawnAtElapsedMs);
      lastDrawnAtElapsedMs = elapsedMs;

      return record.albumArt
        ? drawRecord(record.albumArt, rotationRadians)
        : animations.resting.drawFrame(elapsedMs);
    },
  };
};

const createScene = (scene: SceneDescription): Scene => {
  switch (scene.name) {
    case "startup":
      return animations.startup;
    case "stillStarting":
      return stillStarting;
    case "qr": {
      const qr = drawQR(scene.url);
      return { drawFrame: () => qr };
    }
    case "record":
      return createRecordScene();
  }
};

mainThread.on("message", (message: ScreenRequest) => {
  switch (message.request) {
    case "show":
      return screen.show(createScene(message.scene));
    case "updateRecord":
      record = message.record;
      return;
    case "showStatus":
      return screen.showStatus(message.statusName);
    case "hideStatus":
      return screen.hideStatus(message.statusName);
    case "showStatusFor":
      return screen.showStatusFor(message.statusName, message.durationMs);
    case "turnOff": {
      screen.turnOff();

      const turnedOffSignal = new Int32Array(message.turnedOffSignal);
      Atomics.store(turnedOffSignal, 0, 1);
      Atomics.notify(turnedOffSignal, 0);

      // Ends this thread alone. Left running, it could draw one more frame before the app had gone
      process.exit();
    }
  }
});

mainThread.postMessage(READY);
