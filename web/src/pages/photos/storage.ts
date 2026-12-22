import type { Status } from "../../api/types";
import { RESERVED_BYTES } from "../../display/storage";
import { MAX_ALBUMS, MAX_PHOTOS } from "./albums";

/** What a photo takes on the display, near enough, until there are some to go by. */
const USUAL_PHOTO_BYTES = 80 * 1024;

/** About how many more photos the display can take, to two figures, or null when nobody knows. */
export const estimateRoom = (storage: Status["storage"]): number | null => {
  if (storage.total_bytes === 0) return null;
  const { photo_count, photos_bytes, free_bytes } = storage;
  const photoBytes = photos_bytes > 0 && photo_count > 0 ? photos_bytes / photo_count : USUAL_PHOTO_BYTES;
  const onCard = Math.floor(Math.max(0, free_bytes - RESERVED_BYTES) / photoBytes);
  // A large card has room for more than the albums do
  const room = Math.min(onCard, MAX_ALBUMS * MAX_PHOTOS - photo_count);
  const step = 10 ** Math.max(0, String(room).length - 2);
  return Math.floor(room / step) * step;
};
