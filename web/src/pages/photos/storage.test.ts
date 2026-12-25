import { expect, test } from "vitest";

import { estimateRoom } from "./storage";

const MEGABYTE = 1024 ** 2;
const storage = {
  directory: "/data/app", read_only: false, total_bytes: 30_000 * MEGABYTE, free_bytes: 200 * MEGABYTE,
  photos_bytes: 0, photo_count: 0,
};

test.each([
  ["by the photos there are", { free_bytes: 1_200 * MEGABYTE, photo_count: 100, photos_bytes: 10 * MEGABYTE }, 10_000],
  ["by a usual photo while there are none", { free_bytes: 201 * MEGABYTE }, 12],
  ["no more than the albums hold", { free_bytes: 29_000 * MEGABYTE, photo_count: 46, photos_bytes: 3 * MEGABYTE }, 24_000],
  ["none on a full card", { free_bytes: 0 }, 0],
  ["nothing where nobody knows", { total_bytes: 0 }, null],
])("the room left is told %s", (_, change, room) => {
  expect(estimateRoom({ ...storage, ...change })).toBe(room);
});
