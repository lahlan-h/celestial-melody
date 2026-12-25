import { expect, test } from "vitest";

import type { Album } from "../../api/types";
import { describeAlbum, describeAlbums, describeUploads } from "./sentences";
import type { Upload } from "./upload/queue";

const album = (name: string, photoCount: number, isInRotation = true): Album => ({
  id: name,
  name,
  in_rotation: isInRotation,
  photo_count: photoCount,
  cover_photo_id: null,
});

test.each([
  ["no albums", [], "No photos yet. Add some, and the display can show them."],
  ["nothing chosen", [album("Summer", 3, false)], "None of your albums are chosen for the display."],
  ["an empty one chosen", [album("Summer", 0)], "Summer is chosen, but it is empty."],
  ["one photo", [album("Summer", 1)], "1 photo from Summer is on the display."],
  ["two albums", [album("Summer", 3), album("Garden", 4)], "7 photos from Summer and Garden are on the display."],
  [
    "several albums, of which an empty and an unchosen one do not count",
    [album("A", 1), album("B", 1), album("C", 1), album("D", 0), album("E", 9, false)],
    "3 photos from 3 albums are on the display.",
  ],
])("the sentence for %s", (_, albums, sentence) => expect(describeAlbums(albums, true)).toBe(sentence));

test("photos that are not showing now are ready", () => {
  expect(describeAlbums([album("Summer", 2)], false)).toBe("2 photos from Summer are ready for the display.");
});

test.each([
  [0, true, "Summer is empty."],
  [1, false, "Summer has 1 photo."],
  [14, true, "Summer has 14 photos and is chosen for the display."],
  [500, true, "Summer is full. An album holds 500 photos."],
])("an album of %i photos", (count, isInRotation, sentence) =>
  expect(describeAlbum("Summer", count, isInRotation)).toBe(sentence),
);

test.each<[Upload["state"][], string]>([
  [["added", "sending", "waiting"], "Adding 2 of 3 to Summer"],
  [["failed", "held"], "Waiting for the display to answer"],
  [["waiting", "waiting"], "2 photos waiting to go to Summer"],
  [["failed"], "1 photo couldn't be added to Summer"],
])("photos that are %j", (states, sentence) => {
  const uploads = states.map((state) => ({ state }) as Upload);
  expect(describeUploads(uploads, "Summer")).toBe(sentence);
});
