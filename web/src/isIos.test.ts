import { expect, test, vi } from "vitest";

import { isIos } from "./isIos";

const IPHONE = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_7 like Mac OS X) AppleWebKit/605.1.15 Version/26.0 Safari/604.1";
const MAC = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/605.1.15 Version/26.0 Safari/605.1.15";
const ANDROID = "Mozilla/5.0 (Linux; Android 10; K) AppleWebKit/537.36 Chrome/143.0.0.0 Mobile Safari/537.36";

test.each([
  ["an iPhone", IPHONE, "iPhone", 5, true],
  ["an iPad that says it is a Mac", MAC, "MacIntel", 5, true],
  ["a Mac", MAC, "MacIntel", 0, false],
  ["an Android phone", ANDROID, "Linux armv81", 5, false],
])("%s is told apart", (_, userAgent, platform, maxTouchPoints, expected) => {
  vi.stubGlobal("navigator", { userAgent, platform, maxTouchPoints });
  expect(isIos()).toBe(expected);
});
