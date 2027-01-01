import { expect, test } from "vitest";

import type { Settings } from "../api/types";
import { nameForest, needsPlace, needsTarget, readCorners, SHOW_CHOICES, WIDGETS } from "./options";

test("a time of the schedule can switch the display off or show any layout", () => {
  expect(SHOW_CHOICES.map(({ value }) => value)).toEqual(["off", "planets", "weather", "forest", "garden", "photos", "now-playing"]);
});

test("only what the display knows by itself can be in a corner without a place", () => {
  expect(WIDGETS.filter((widget) => !needsPlace(widget))).toEqual([
    "date", "moon", "books-read", "books-target", "books-left", "none",
  ]);
});

test("only the share of a target and what is left of it need one", () => {
  expect(WIDGETS.filter(needsTarget)).toEqual(["books-target", "books-left"]);
});

test("what counts books stands in place of what its corner holds, and the version before has nothing that does", () => {
  const planets = { corners: ["date", "none", "weather", "moon"] } as unknown as Settings["planets"];
  expect(readCorners(planets)).toEqual(planets.corners);
  expect(readCorners({ ...planets, book_corners: ["none", "books-read", "none", "books-left"] })).toEqual([
    "date", "books-read", "weather", "books-left",
  ]);
});

test.each([
  ["fern-hollow", "Fern hollow"],
  ["golden-bend", "Golden bend"],
  ["moon-ring", "Moon ring"],
  ["giants-at-dawn", "Giants at dawn"],
  ["hollow-log", "Hollow log"],
  ["fallen-giant", "Fallen giant"],
])("the forest %s is called %s", (background, title) => {
  expect(nameForest(background)).toBe(title);
});
