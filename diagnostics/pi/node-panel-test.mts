// Shows the record on the panel through Node and the rpi-led-matrix binding, as celestial-melody does, and
// times every frame. It runs inside the released image on the Pi, so the paths are the image's own.
//
//   node --import tsx node-panel-test.mts product [--panel=steady] [--seconds=N] [--label=TEXT]
//     The product's own Matrix, render loop and record scene, spinning the test cover. Spotify, Wi-Fi and
//     the settings page are left out. With --panel=steady the render loop and scene are still the
//     product's, but the panel is opened at a setting where its refresh thread sleeps for part of every
//     refresh, so the two settings can be compared with everything else the same.
//
//   node --import tsx node-panel-test.mts play --frames=FILE [--refreshes-per-frame=N] [--frame-step=N]
//        [--dither-bits=N] [--limit-refresh=N] [--pwm-bits=N] [--lsb-nanoseconds=N] [--seconds=N]
//        [--label=TEXT]
//     The frames of FILE in turn, one handed over at each refresh of the panel rather than on a timer.
//     This is what hwtest's "play" does, so the two can be told apart by eye and by their numbers.
import { readFileSync } from "node:fs";
import { PerformanceObserver } from "node:perf_hooks";

import Matrix from "/app/packages/ada5407/src/index.ts";
import { Screen } from "/app/packages/core/src/screen.ts";
import { drawAlbumArt, drawRecord } from "/app/packages/display/src/index.ts";
import type { Display, Frame, Scene } from "/app/packages/display/src/index.ts";
import { Font, GpioMapping, LedMatrix, RuntimeFlag } from "/app/node_modules/rpi-led-matrix/dist/index.js";

const PANEL_SIZE = 64;
const FRAME_BYTES = PANEL_SIZE * PANEL_SIZE * 3;
const LABEL_MS = 2500;
const RECORD_REVOLUTIONS_PER_MINUTE = 10;
const RECORD_RADIANS_PER_MS = (RECORD_REVOLUTIONS_PER_MINUTE * 2 * Math.PI) / 60_000;

const [mode, ...flagArguments] = process.argv.slice(2);
const flags = Object.fromEntries(flagArguments.map((argument) => argument.replace(/^--/, "").split("=")));
const seconds = Number(flags["seconds"] ?? 12);
const label: string | undefined = flags["label"];

const temperatureCelsius = () => Number(readFileSync("/sys/class/thermal/thermal_zone0/temp", "utf8")) / 1000;

const describe = (name: string, values: number[]) => {
  const sorted = [...values].sort((a, b) => a - b);
  const at = (fraction: number) => sorted[Math.min(sorted.length - 1, Math.floor(fraction * sorted.length))].toFixed(2);
  return `${name} in ms: least ${at(0)}, median ${at(0.5)}, 99% under ${at(0.99)}, 99.9% under ${at(0.999)}, most ${at(1)}`;
};

const gapsBetween = (times: number[]) => times.slice(1).map((time, index) => time - times[index]);

const sleepBlocking = (ms: number) => Atomics.wait(new Int32Array(new SharedArrayBuffer(4)), 0, 0, ms);

const temperatureAtStart = temperatureCelsius();
const startedAt = performance.now();
const secondsIn = (time: number) => ((time - startedAt) / 1000).toFixed(2);

// Every pause of V8's garbage collector, to set beside the slow frames
const collections: { at: number; ms: number }[] = [];
new PerformanceObserver((list) => {
  for (const entry of list.getEntries()) collections.push({ at: entry.startTime, ms: entry.duration });
}).observe({ entryTypes: ["gc"] });

const SLOW_MS = 50;

/**
 * Prints when each slow thing happened, in seconds since the test began, so a slow start can be told from
 * slowness that keeps coming back
 */
const printSlow = (name: string, events: { at: number; ms: number }[]) => {
  const slow = events.filter(({ ms }) => ms > SLOW_MS);
  const list = slow.slice(0, 40).map(({ at, ms }) => `${secondsIn(at)}s(${ms.toFixed(0)}ms)`).join(" ");
  console.log(`${name} over ${SLOW_MS} ms: ${slow.length}${slow.length ? ", at " + list : ""}`);
};

const printProcess = () => {
  const usage = process.resourceUsage();
  const longestCollection = Math.max(0, ...collections.map(({ ms }) => ms));
  console.log(
    `garbage collections: ${collections.length}, longest ${longestCollection.toFixed(1)} ms |`,
    `page faults that read from disk or swap: ${usage.majorPageFault} | memory ${Math.round(process.memoryUsage.rss() / 1e6)} MB`,
  );
};

/** Stands in for the product's Matrix with the same show(), at the setting the watched test F7 used */
const openSteadyPanel = (): Display => {
  const driver = new LedMatrix(
    {
      ...LedMatrix.defaultMatrixOptions(),
      rows: PANEL_SIZE,
      cols: PANEL_SIZE,
      hardwareMapping: GpioMapping.AdafruitHatPwm,
      pwmLsbNanoseconds: 65,
      limitRefreshRateHz: 150,
    },
    { ...LedMatrix.defaultRuntimeOptions(), dropPrivileges: RuntimeFlag.Off },
  );
  return {
    show(frame: Frame) {
      driver.drawBuffer(Buffer.from(frame.buffer, frame.byteOffset, frame.byteLength), PANEL_SIZE, PANEL_SIZE).sync();
    },
  };
};

if (mode === "product") {
  const matrix: Display = flags["panel"] === "steady" ? openSteadyPanel() : new Matrix();
  const shownAt: number[] = [];
  const showMs: number[] = [];
  const drawMs: number[] = [];
  const draws: { at: number; ms: number }[] = [];

  const timedMatrix: Display = {
    show(frame) {
      const startedAt = performance.now();
      matrix.show(frame);
      shownAt.push(performance.now());
      showMs.push(performance.now() - startedAt);
    },
  };

  // The record scene as packages/core/src/screen-thread-worker.ts makes it, always spinning
  const albumArt = drawAlbumArt(readFileSync("/kit/test-cover.jpg"));
  let rotationRadians = 0;
  let lastDrawnAtElapsedMs = 0;
  const recordScene: Scene = {
    drawFrame(elapsedMs) {
      const startedAt = performance.now();
      rotationRadians += RECORD_RADIANS_PER_MS * (elapsedMs - lastDrawnAtElapsedMs);
      lastDrawnAtElapsedMs = elapsedMs;
      const frame = drawRecord(albumArt, rotationRadians);
      drawMs.push(performance.now() - startedAt);
      draws.push({ at: startedAt, ms: performance.now() - startedAt });
      return frame;
    },
  };

  const screen = new Screen(timedMatrix);
  screen.show(recordScene);

  setTimeout(() => {
    console.log(`--- ${label ?? ""}: node product ${flagArguments.join(" ")}`);
    console.log(`frames: ${shownAt.length} in ${seconds} s = ${(shownAt.length / seconds).toFixed(1)} a second`);
    console.log(describe("gap between frames reaching the panel", gapsBetween(shownAt)));
    console.log(describe("drawing a frame", drawMs));
    console.log(describe("handing a frame to the panel (waits for its refresh)", showMs));
    printSlow("gaps between frames", gapsBetween(shownAt).map((ms, index) => ({ at: shownAt[index], ms })));
    printSlow("draws", draws);
    printSlow("garbage collections", collections);
    printProcess();
    console.log(`temperature: ${temperatureAtStart} C at start, ${temperatureCelsius()} C at end, node ${process.version}`);
    screen.turnOff();
    process.exit(0);
  }, seconds * 1000);
} else if (mode === "play") {
  const frames = readFileSync(flags["frames"]);
  const frameCount = frames.length / FRAME_BYTES;
  const refreshesPerFrame = Number(flags["refreshes-per-frame"] ?? 1);
  const frameStep = Number(flags["frame-step"] ?? 1);

  // The product's options (packages/ada5407/src/index.ts), unless a flag says otherwise
  const matrix = new LedMatrix(
    {
      ...LedMatrix.defaultMatrixOptions(),
      rows: PANEL_SIZE,
      cols: PANEL_SIZE,
      hardwareMapping: GpioMapping.AdafruitHatPwm,
      pwmDitherBits: Number(flags["dither-bits"] ?? 2),
      limitRefreshRateHz: Number(flags["limit-refresh"] ?? 200),
      pwmBits: Number(flags["pwm-bits"] ?? 11) as 11,
      pwmLsbNanoseconds: Number(flags["lsb-nanoseconds"] ?? 130),
    },
    { ...LedMatrix.defaultRuntimeOptions(), dropPrivileges: RuntimeFlag.Off },
  );

  if (label) {
    matrix.font(new Font("label", "/kit/10x20.bdf")).fgColor(0x787878).clear().drawText(label, 22, 25).sync();
    sleepBlocking(LABEL_MS);
  }

  const refreshedAt: number[] = [];
  const playingFrom = performance.now();

  for (let refreshNumber = 0; performance.now() - playingFrom < seconds * 1000; refreshNumber++) {
    const frameNumber = (Math.floor(refreshNumber / refreshesPerFrame) * frameStep) % frameCount;
    matrix.drawBuffer(frames.subarray(frameNumber * FRAME_BYTES, (frameNumber + 1) * FRAME_BYTES), PANEL_SIZE, PANEL_SIZE);
    matrix.sync();
    refreshedAt.push(performance.now());
  }

  const gaps = gapsBetween(refreshedAt);
  const median = [...gaps].sort((a, b) => a - b)[Math.floor(gaps.length / 2)];
  // As in hwtest: a refresh that really ran late is followed by one of the usual length
  const lateRefreshes = gaps.filter((gap, index) => gap > median * 1.2 && gap + (gaps[index + 1] ?? median) >= median * 2.2);

  console.log(`--- ${label ?? ""}: node play ${flagArguments.join(" ")}`);
  console.log(`refreshes: ${refreshedAt.length} in ${seconds} s = ${(refreshedAt.length / seconds).toFixed(1)} Hz`);
  console.log(describe("gap", gaps));
  console.log(`late refreshes (over 1.2 of the median, and not made up by the next): ${lateRefreshes.length}`);
  printSlow("gaps between refreshes", gaps.map((ms, index) => ({ at: refreshedAt[index], ms })));
  printSlow("garbage collections", collections);
  printProcess();
  console.log(`temperature: ${temperatureAtStart} C at start, ${temperatureCelsius()} C at end, node ${process.version}`);
  matrix.clear().sync();
  matrix.clear().sync();
  process.exit(0);
} else {
  console.error("usage: node-panel-test.mts <product|play> [flags]");
  process.exit(1);
}
