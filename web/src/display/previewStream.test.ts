import { beforeEach, expect, test, vi } from "vitest";

import { decodeFrame, followPreview } from "./previewStream";

const encode = (bytes: Uint8Array) => btoa(String.fromCharCode(...bytes));

const makeFrame = () => {
  const bytes = new Uint8Array(64 * 64 * 3);
  bytes.set([10, 20, 30], 0);
  bytes.set([40, 50, 255], (64 * 1 + 2) * 3);
  return bytes;
};

test("a frame becomes opaque pixels in the same order", () => {
  const pixels = decodeFrame(encode(makeFrame()))!;
  expect(pixels).toHaveLength(64 * 64 * 4);
  expect([...pixels.slice(0, 4)]).toEqual([10, 20, 30, 255]);
  const third = (64 * 1 + 2) * 4;
  expect([...pixels.slice(third, third + 4)]).toEqual([40, 50, 255, 255]);
});

test.each([["", "nothing"], ["AAAA", "a frame of another size"], ["not base64!", "text"]])(
  "%j is not a frame",
  (text) => expect(decodeFrame(text)).toBeNull(),
);

class FakeEventSource extends EventTarget {
  static opened: FakeEventSource[] = [];
  onerror: (() => void) | null = null;
  isClosed = false;
  constructor() {
    super();
    FakeEventSource.opened.push(this);
  }
  close() {
    this.isClosed = true;
  }
}

beforeEach(() => {
  FakeEventSource.opened = [];
  vi.stubGlobal("EventSource", FakeEventSource);
  vi.useFakeTimers();
});

test("a stream that ends is opened again by itself, until nobody follows it", () => {
  const onFrame = vi.fn();
  const onState = vi.fn();
  const stop = followPreview({ onFrame, onState });
  const [first] = FakeEventSource.opened;
  first!.dispatchEvent(new MessageEvent("frame", { data: encode(makeFrame()) }));
  expect(onFrame).toHaveBeenCalledOnce();
  expect(onState).toHaveBeenLastCalledWith("live");

  first!.onerror!();
  expect(onState).toHaveBeenLastCalledWith("lost");
  expect(first!.isClosed).toBe(true);
  vi.advanceTimersByTime(3_000);
  expect(FakeEventSource.opened).toHaveLength(2);

  FakeEventSource.opened[1]!.onerror!();
  stop();
  vi.advanceTimersByTime(10_000);
  expect(FakeEventSource.opened).toHaveLength(2);
});
