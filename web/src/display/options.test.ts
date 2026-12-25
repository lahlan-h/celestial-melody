import { expect, test } from "vitest";

import { nameForest, needsPlace, SHOW_CHOICES, WIDGETS } from "./options";

test("a time of the schedule can switch the display off or show any layout", () => {
  expect(SHOW_CHOICES.map(({ value }) => value)).toEqual(["off", "planets", "weather", "forest", "photos", "now-playing"]);
});

test("only what the display knows by itself can be in a corner without a place", () => {
  expect(WIDGETS.filter((widget) => !needsPlace(widget))).toEqual(["date", "moon", "none"]);
});

test.each([
  ["moonlit-hollow", "Moonlit hollow"],
  ["the-old-stone-bridge", "The old stone bridge"],
  ["placeholder", "Placeholder"],
])("the forest %s is called %s", (background, title) => {
  expect(nameForest(background)).toBe(title);
});
