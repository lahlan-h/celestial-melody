import type { Status } from "../api/types";

/** The display takes no photos while less than this is free, so that it always has room to update itself. */
export const RESERVED_BYTES = 200 * 1024 * 1024;

export type StorageTrouble = "read-only" | "full" | null;

/** Why the display cannot take any photo now, or null when it can or nobody knows. */
export const findStorageTrouble = (storage: Status["storage"] | undefined): StorageTrouble => {
  if (!storage) return null;
  if (storage.read_only) return "read-only";
  return storage.total_bytes > 0 && storage.free_bytes < RESERVED_BYTES ? "full" : null;
};
