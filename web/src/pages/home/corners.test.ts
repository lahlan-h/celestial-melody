import { expect, test } from "vitest";

import type { Corners } from "../../api/types";
import { placeWidget } from "./corners";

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
