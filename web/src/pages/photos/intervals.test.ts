import { expect, test } from "vitest";

import { listIntervals, listPhotoCounts } from "./intervals";

test("a number that was set some other way is offered in its place", () => {
  expect(listIntervals(45).map(({ name }) => name)).toEqual([
    "5 seconds", "10 seconds", "30 seconds", "45 seconds", "Minute", "5 minutes", "Hour",
  ]);
  expect(listPhotoCounts(1).map(({ name }) => name)).toEqual([
    "Never", "Every photo", "Every 3 photos", "Every 5 photos", "Every 10 photos", "Every 20 photos",
  ]);
  expect(listPhotoCounts(0)).toHaveLength(5);
});
