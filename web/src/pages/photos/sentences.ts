import type { Album } from "../../api/types";
import { formatCount } from "../../display/format";
import type { StorageTrouble } from "../../display/storage";
import { MAX_PHOTOS } from "./albums";
import { countSettled, isUnfinished, type Upload } from "./upload/queue";

/** Longer lists of names are only counted. */
const MOST_NAMES = 2;

/** What stands in the way of adding a photo. */
export const TROUBLE_SENTENCES: Record<NonNullable<StorageTrouble>, string> = {
  "read-only": "The display can't write to its memory card, so photos can't be changed.",
  full: "There's no room for more photos. Remove some to add new ones.",
};

/** Says which photos the display has to show, for the top of the Photos page. */
export const describeAlbums = (albums: readonly Album[], isShowingPhotos: boolean): string => {
  if (albums.length === 0) return "No photos yet. Add some, and the display can show them.";
  const chosen = albums.filter((album) => album.in_rotation);
  if (chosen.length === 0) return "None of your albums are chosen for the display.";
  const filled = chosen.filter((album) => album.photo_count > 0);
  if (filled.length === 0) {
    return chosen.length === 1 ? `${chosen[0]!.name} is chosen, but it is empty.` : "The albums you chose are empty.";
  }

  const count = filled.reduce((sum, album) => sum + album.photo_count, 0);
  const names =
    filled.length > MOST_NAMES ? `${filled.length} albums` : filled.map((album) => album.name).join(" and ");
  const place = isShowingPhotos ? "on" : "ready for";
  return `${formatCount(count, "photo")} from ${names} ${count === 1 ? "is" : "are"} ${place} the display.`;
};

/** Says what is in an album, for the top of its page. */
export const describeAlbum = (name: string, photoCount: number, isInRotation: boolean): string => {
  if (photoCount === 0) return `${name} is empty.`;
  if (photoCount >= MAX_PHOTOS) return `${name} is full. An album holds ${MAX_PHOTOS} photos.`;
  return `${name} has ${formatCount(photoCount, "photo")}${isInRotation ? " and is chosen for the display" : ""}.`;
};

/** Says how an album's new photos are getting on. They are all of one album, and at least one. */
export const describeUploads = (uploads: readonly Upload[], albumName: string): string => {
  const isIn = (state: Upload["state"]) => uploads.some((upload) => upload.state === state);
  if (!uploads.some(isUnfinished)) {
    return `${formatCount(uploads.length, "photo")} couldn't be added to ${albumName}`;
  }
  if (isIn("held")) return "Waiting for the display to answer";
  if (!isIn("preparing") && !isIn("sending") && !isIn("added")) {
    return `${formatCount(uploads.length, "photo")} waiting to go to ${albumName}`;
  }
  return `Adding ${countSettled(uploads) + 1} of ${uploads.length} to ${albumName}`;
};
