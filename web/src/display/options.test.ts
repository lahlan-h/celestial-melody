import { expect, test } from "vitest";

import { needsPlace, SHOW_CHOICES, WIDGETS } from "./options";

test("a time of the schedule can switch the display off or show any layout", () => {
  expect(SHOW_CHOICES.map(({ value }) => value)).toEqual(["off", "planets", "weather", "photos", "now-playing"]);
});

test("only what the display knows by itself can be in a corner without a place", () => {
  expect(WIDGETS.filter((widget) => !needsPlace(widget))).toEqual(["date", "moon", "none"]);
});
