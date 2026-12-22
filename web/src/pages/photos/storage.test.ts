import { expect, test } from "vitest";

import { findStorageTrouble } from "./storage";

const MEGABYTE = 1024 ** 2;
const storage = {
  directory: "/data/app", read_only: false, total_bytes: 30_000 * MEGABYTE, free_bytes: 200 * MEGABYTE,
  photos_bytes: 0, photo_count: 0,
};

test.each([
  ["room for photos", {}, null],
  ["less than the display keeps free", { free_bytes: 200 * MEGABYTE - 1 }, "full"],
  ["a card that cannot be written to", { read_only: true, free_bytes: 0 }, "read-only"],
  ["a size nobody knows", { total_bytes: 0, free_bytes: 0 }, null],
])("%s", (_, change, trouble) => {
  expect(findStorageTrouble({ ...storage, ...change })).toBe(trouble);
});
