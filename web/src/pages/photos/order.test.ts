import { expect, test } from "vitest";

import { findPlace, moveItem, placeWhileMoving } from "./order";

const LETTERS = ["a", "b", "c", "d", "e"];

test.each([
  ["later", 1, 3, "acdbe"],
  ["earlier", 3, 0, "dabce"],
  ["to the end", 0, 4, "bcdea"],
  ["nowhere", 2, 2, "abcde"],
])("an item moves %s and the others close up", (_, from, to, expected) => {
  expect(moveItem(LETTERS, from, to).join("")).toBe(expected);
  expect(LETTERS.join("")).toBe("abcde");
});

test("while a photo is held, each stands where it will be once it is let go", () => {
  for (let from = 0; from < LETTERS.length; from++) {
    for (let to = 0; to < LETTERS.length; to++) {
      const shown: string[] = [];
      LETTERS.forEach((letter, index) => (shown[placeWhileMoving(index, from, to)] = letter));
      expect(shown).toEqual(moveItem(LETTERS, from, to));
    }
  }
});

// Three across with eight photos: squares of 100 with 10 between them
const GRID = { columns: 3, cell: 100, gap: 10, count: 8 };

test.each([
  ["the first photo", 50, 50, 0],
  ["the end of a row", 270, 50, 2],
  ["the second row", 160, 160, 4],
  ["left of the grid", -40, 160, 3],
  ["right of the grid", 900, 50, 2],
  ["above the grid", 50, -200, 0],
  ["the gap after the last photo", 270, 270, 7],
  ["below the grid", 50, 2_000, 7],
])("the place under a finger at %s", (_, x, y, place) => {
  expect(findPlace(x, y, GRID)).toBe(place);
});
