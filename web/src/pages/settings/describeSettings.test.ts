import { expect, test } from "vitest";

import type { ScheduleEntry, Settings } from "../../api/types";
import { describeCorners, describeForest, describeGarden, describeSchedule, describeSpecialDays, describeSpotify } from "./describeSettings";

test("the corners are named without the empty ones", () => {
  const planets = { view: "planets", corners: ["date", "none", "high-low", "moon"] } as unknown as Settings["planets"];
  expect(describeCorners(planets)).toBe("Round the planets: date, high and low and moon phase");
  expect(describeCorners({ ...planets, view: "galaxy" })).toBe("Round the galaxy: date, high and low and moon phase");
  expect(describeCorners({ ...planets, corners: ["none", "none", "none", "none"] })).toBe("All four corners are empty");
});

test("a corner that counts books is named by what it counts", () => {
  const planets = {
    view: "planets", corners: ["date", "none", "none", "moon"], book_corners: ["none", "none", "none", "books-left"],
  } as unknown as Settings["planets"];
  expect(describeCorners(planets)).toBe("Round the planets: date and books to go");
});

test.each([
  [true, true, "With the time and the number of books"],
  [true, false, "With the time"],
  [false, true, "With the number of books"],
  [false, false, "The garden alone"],
])("a garden with its time %s and its number %s is described", (clock_shown, count_shown, words) => {
  expect(describeGarden({ clock_shown, count_shown })).toBe(words);
});

test("the forest is named, with its clock or without", () => {
  const forest = { background: "moonlit-hollow", clock_shown: true } as Settings["forest"];
  expect(describeForest(forest)).toBe("Moonlit hollow, with a clock");
  expect(describeForest({ ...forest, clock_shown: false })).toBe("Moonlit hollow, without a clock");
});

test("the schedule says when the display is off, or how many times there are", () => {
  const night: ScheduleEntry = { from: "22:30", to: "07:00", show: "off", brightness: 60 };
  const morning: ScheduleEntry = { from: "07:00", to: "09:00", show: "weather", brightness: 60 };
  expect(describeSchedule({ enabled: true, entries: [morning, night] }, false)).toBe("Off from 10:30\u00a0pm to 7\u00a0am");
  expect(describeSchedule({ enabled: true, entries: [morning] }, true)).toBe("1 time set");
  expect(describeSchedule({ enabled: true, entries: [] }, true)).toBe("The display stays on all day");
  expect(describeSchedule({ enabled: false, entries: [night] }, true)).toBe("The display stays on all day");
});

test("the special days are named by their day of the year", () => {
  const days = { birthday: null, anniversary: null, valentines: true, new_year: true, christmas_decorations: true, birthday_decorations: true };
  expect(describeSpecialDays(days)).toBe("Add a birthday or an anniversary");
  expect(describeSpecialDays({ ...days, birthday: "2001-02-28", anniversary: "2003-01-01" })).toBe(
    "Birthday 28 February, Anniversary 1 January",
  );
});

test("Spotify says whether it takes over only when it can", () => {
  const spotify = { configured: true, linked: true, account: "", error: "", playing: null };
  expect(describeSpotify(spotify, { takes_over: true })).toBe("Takes over when music plays");
  expect(describeSpotify(spotify, { takes_over: false })).toBe("Linked");
  expect(describeSpotify({ ...spotify, linked: false }, { takes_over: true })).toBe("Not linked");
  expect(describeSpotify({ ...spotify, linked: false, configured: false }, { takes_over: true })).toBe(
    "Not set up on this display",
  );
});
