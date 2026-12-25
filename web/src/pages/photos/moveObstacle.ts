import { useStatus } from "../../api/status";
import { findStorageTrouble } from "../../display/storage";
import { isUnfinished } from "./upload/queue";
import { useUploads } from "./upload/uploads";

/** Says why the photos of an album cannot be put in another order now, or nothing when they can. */
export const useMoveObstacle = (albumId: string): string => {
  const { data: status } = useStatus();
  const uploads = useUploads();

  if (findStorageTrouble(status?.storage) === "read-only") {
    return "The order can't be saved while the display can't write to its memory card.";
  }
  // The display wants every photo of the album named, and more are arriving
  const isAdding = uploads.some((upload) => upload.albumId === albumId && isUnfinished(upload));
  return isAdding ? "The order can be changed once the new photos are all there." : "";
};
