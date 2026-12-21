import { Worker } from "node:worker_threads";

import type { Display, Frame, StatusName } from "@celestial-melody/display";
import { READY } from "./screen-thread-messages";
import type { Record, SceneDescription, ScreenRequest } from "./screen-thread-messages";

const TURNED_OFF_TIMEOUT_MS = 1_000;

/**
 * The screen, drawn on a thread of its own. The app's main thread also answers the settings page, talks to
 * Spotify and runs Wi-Fi commands, and a frame drawn there is late whenever any of those holds it up
 */
export class ScreenThread {
  private readonly thread = new Worker(new URL("./screen-thread-worker.ts", import.meta.url));
  /** Settles once the drawing thread has the panel. A scene shown sooner is part over when first drawn */
  readonly isReady: Promise<void>;

  /**
   * The Mac's stand-in panel draws in the terminal, which belongs to the main thread, so its frames are
   * sent back here to show. The real panel is driven from the drawing thread and none is passed
   */
  constructor(standInPanel?: Display) {
    // A screen that has stopped drawing looks like a stuck display. Ending the app has Docker start it again
    this.thread.on("error", (error) => {
      console.error(error);
      process.exit(1);
    });

    this.isReady = new Promise((resolve) => {
      this.thread.on("message", (message: typeof READY | Frame) => {
        if (message === READY) resolve();
        else standInPanel?.show(message);
      });
    });
  }

  show(scene: SceneDescription): void {
    this.send({ request: "show", scene });
  }

  updateRecord(record: Record): void {
    this.send({ request: "updateRecord", record });
  }

  showStatus(statusName: StatusName): void {
    this.send({ request: "showStatus", statusName });
  }

  hideStatus(statusName: StatusName): void {
    this.send({ request: "hideStatus", statusName });
  }

  showStatusFor(statusName: StatusName, durationMs: number): void {
    this.send({ request: "showStatusFor", statusName, durationMs });
  }

  /**
   * Leaves the panel dark, and returns once it is. This runs as the app exits, when nothing that has to be
   * waited for with a promise gets to finish, so the main thread stops here until the drawing thread is done
   */
  turnOff(): void {
    const turnedOffSignal = new SharedArrayBuffer(Int32Array.BYTES_PER_ELEMENT);

    this.send({ request: "turnOff", turnedOffSignal });
    Atomics.wait(new Int32Array(turnedOffSignal), 0, 0, TURNED_OFF_TIMEOUT_MS);
  }

  private send(request: ScreenRequest): void {
    this.thread.postMessage(request);
  }
}
