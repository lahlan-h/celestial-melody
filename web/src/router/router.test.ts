import { beforeEach, expect, test, vi } from "vitest";

import { isSheetOpen, readAddress, readSheets } from "./history";
import { navigate, parseRoute, toHref } from "./router";
import { closeSheets, leaveSheet, openSheet } from "./sheets";

test.each([
  ["", "home", null, null],
  ["#/", "home", null, null],
  ["#/photos", "photos", null, null],
  ["#/photos/00000000000000a1", "photos", "00000000000000a1", null],
  ["#/photos/00000000000000a1/rearrange", "photos", "00000000000000a1", "rearrange"],
  ["#/weather/", "weather", null, null],
  ["#/settings/software", "settings", "software", null],
  ["#/nowhere/at-all", "home", null, null],
  ["#/settings/%E0%A4%A", "settings", null, null],
])("the address %j is the page %s with the detail %s and the mode %s", (hash, page, detail, mode) => {
  expect(parseRoute(hash)).toMatchObject({ page, detail, mode });
});

test("what follows the question mark is read apart from the page", () => {
  const route = parseRoute("#/settings/spotify?linked=1");
  expect(route).toMatchObject({ page: "settings", detail: "spotify" });
  expect(route.query.get("linked")).toBe("1");
});

test("an address that was written is read back as it was", () => {
  expect(parseRoute(toHref("photos", "a/b c", "rearrange"))).toMatchObject({ detail: "a/b c", mode: "rearrange" });
});

const sheetNames = () => readSheets().map(({ name }) => name);
const pressBack = async () => {
  const gone = new Promise((resolve) => window.addEventListener("popstate", resolve, { once: true }));
  window.history.back();
  await gone;
};
const arrivesAt = (address: string, ...sheets: string[]) =>
  vi.waitFor(() => {
    expect(readAddress()).toBe(address);
    expect(sheetNames()).toEqual(sheets);
  });

beforeEach(() => {
  // Each test starts where the dashboard does when it is opened
  window.history.pushState(null, "", "#/");
  window.dispatchEvent(new PopStateEvent("popstate"));
});

test("Back leads from an album to the albums, and from there Home", async () => {
  navigate("photos");
  navigate("photos", "a1");
  navigate("photos", "a1", "rearrange");
  expect(readAddress()).toBe("#/photos/a1/rearrange");
  await pressBack();
  expect(readAddress()).toBe("#/photos/a1");
  await pressBack();
  expect(readAddress()).toBe("#/photos");
  await pressBack();
  expect(readAddress()).toBe("#/");
});

test("Back leads Home from every page, whichever came before it", async () => {
  navigate("weather");
  navigate("settings");
  await pressBack();
  expect(readAddress()).toBe("#/");
});

test("another page is reached from inside an album without passing through the albums", async () => {
  navigate("photos");
  navigate("photos", "a1");
  navigate("weather");
  expect(readAddress()).toBe("#/photos/a1");
  await arrivesAt("#/weather");
  await pressBack();
  expect(readAddress()).toBe("#/");
});

test("Back closes a sheet, and one opened from it before that", async () => {
  navigate("settings");
  openSheet("spotify");
  openSheet("unlink-spotify");
  expect(sheetNames()).toEqual(["spotify", "unlink-spotify"]);
  await pressBack();
  expect(sheetNames()).toEqual(["spotify"]);
  await pressBack();
  expect(sheetNames()).toEqual([]);
  expect(readAddress()).toBe("#/settings");
});

test("Done closes every sheet at once, and Back then leaves the page", async () => {
  navigate("settings");
  openSheet("spotify");
  openSheet("unlink-spotify");
  closeSheets();
  expect(isSheetOpen()).toBe(false);
  await arrivesAt("#/settings");
  await pressBack();
  expect(readAddress()).toBe("#/");
});

test("what is asked for while the browser goes back waits its turn", async () => {
  openSheet("photo", { photo: "p1" });
  closeSheets();
  openSheet("adding");
  await arrivesAt("#/", "adding");

  leaveSheet();
  navigate("photos", "a1");
  await arrivesAt("#/photos/a1");
});

test("going to a page closes the sheets over the one before", async () => {
  openSheet("special-days");
  navigate("weather");
  await arrivesAt("#/weather");
  await pressBack();
  expect(readAddress()).toBe("#/");
});
