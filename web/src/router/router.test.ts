import { expect, test } from "vitest";

import { navigate, parseRoute, toHref } from "./router";

test.each([
  ["", "home", null],
  ["#/", "home", null],
  ["#/photos", "photos", null],
  ["#/photos/00000000000000a1", "photos", "00000000000000a1"],
  ["#/weather/", "weather", null],
  ["#/settings/software", "settings", "software"],
  ["#/nowhere/at-all", "home", null],
  ["#/settings/%E0%A4%A", "settings", null],
])("the address %j is the page %s with the detail %s", (hash, page, detail) => {
  expect(parseRoute(hash)).toMatchObject({ page, detail });
});

test("what follows the question mark is read apart from the page", () => {
  const route = parseRoute("#/settings/spotify?linked=1");
  expect(route).toMatchObject({ page: "settings", detail: "spotify" });
  expect(route.query.get("linked")).toBe("1");
});

test("an address that was written is read back as it was", () => {
  expect(parseRoute(toHref("photos", "a/b c"))).toMatchObject({ page: "photos", detail: "a/b c" });
  navigate("settings", "clock");
  expect(window.location.hash).toBe("#/settings/clock");
});
