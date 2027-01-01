import { expect, test } from "vitest";

import { describeBook, describePastYear, describeReading } from "./describeReading";

test.each([
  [null, null, 0, "No books yet."],
  [2026, null, 0, "No books read in 2026 yet."],
  [2026, null, 1, "1 book read in 2026."],
  [2026, 24, 0, "No books read in 2026 yet, towards your target of 24"],
  [2026, 24, 9, "9 books read in 2026, towards your target of 24"],
  [2026, 24, 24, "24 books read in 2026, which meets your target of 24"],
  [2026, 24, 31, "31 books read in 2026, 7 over your target of 24"],
])("in %s with a target of %s, %i books are said as: %s", (year, target, read, sentence) => {
  const { text, target: named = "" } = describeReading({ year, target, read });
  expect(text + named).toBe(sentence);
});

test("a year that is over says what was read and what was meant to be", () => {
  expect(describePastYear({ year: 2025, target: 20, read: 18 })).toBe("18 books read, target of 20");
  expect(describePastYear({ year: 2025, target: null, read: 1 })).toBe("1 book read");
  expect(describePastYear({ year: 2025, target: 12, read: 0 })).toBe("No books read, target of 12");
});

test("a book says who wrote it and when it was finished, as far as that is known", () => {
  expect(describeBook({ author: "Jane Austen", finished_on: "2026-03-03" })).toBe("Jane Austen, finished 3 March");
  expect(describeBook({ author: "", finished_on: "2026-03-03" })).toBe("finished 3 March");
  expect(describeBook({ author: "", finished_on: null })).toBe("");
});
