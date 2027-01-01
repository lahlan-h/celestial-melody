import { expect, test } from "vitest";

import type { Corners, Settings } from "../../api/types";
import { fillCorner, placeWidget } from "./corners";

const CORNERS: Corners = ["date", "temperature", "none", "moon"];

test("something new takes the corner", () => {
  expect(placeWidget(CORNERS, 0, "sunset")).toEqual({
    corners: ["sunset", "temperature", "none", "moon"],
    swappedWith: null,
  });
});

test("what another corner has swaps with it", () => {
  expect(placeWidget(CORNERS, 0, "moon")).toEqual({ corners: ["moon", "temperature", "none", "date"], swappedWith: 3 });
});

test("an empty corner swaps with a full one", () => {
  expect(placeWidget(CORNERS, 2, "date")).toEqual({ corners: ["none", "temperature", "date", "moon"], swappedWith: 0 });
});

test("a corner is emptied without a swap, whichever others are empty", () => {
  expect(placeWidget(CORNERS, 1, "none")).toEqual({ corners: ["date", "none", "none", "moon"], swappedWith: null });
});

test("choosing what is there already changes nothing", () => {
  expect(placeWidget(CORNERS, 3, "moon")).toEqual({ corners: CORNERS, swappedWith: null });
});

const NO_BOOKS: Corners = ["none", "none", "none", "none"];
const PLANETS = { corners: CORNERS, book_corners: NO_BOOKS } as Settings["planets"];

test("what counts books is kept apart, and its corner remembers what it held", () => {
  const filled = fillCorner(PLANETS, 3, "books-read");
  expect(filled).toEqual({ corners: CORNERS, book_corners: ["none", "none", "none", "books-read"], swappedWith: null });
  expect(fillCorner({ ...PLANETS, ...filled }, 3, "sunset")).toEqual({
    corners: ["date", "temperature", "none", "sunset"], book_corners: NO_BOOKS, swappedWith: null,
  });
});

test("what counts books swaps with another corner as anything else does", () => {
  const withBooks = { ...PLANETS, book_corners: ["books-left", "none", "none", "none"] } as Settings["planets"];
  expect(fillCorner(withBooks, 1, "books-left")).toEqual({
    corners: ["temperature", "temperature", "none", "moon"],
    book_corners: ["none", "books-left", "none", "none"],
    swappedWith: 0,
  });
});
