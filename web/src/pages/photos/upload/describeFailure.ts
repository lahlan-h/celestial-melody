import { toApiError } from "../../../api/client";
import { PhotoError } from "./preparePhoto";

export interface UploadFailure {
  /** A sentence for the owner. */
  reason: string;
  /** Whether sending the same photo again could work. */
  canRetry: boolean;
  /** What else cannot be added for the same reason, so that it is not sent only to be refused. */
  stops: "photo" | "album" | "everything";
}

/** Says what a photo that could not be added means for it and for the photos behind it. */
export const describeFailure = (error: unknown): UploadFailure => {
  if (error instanceof PhotoError) return { reason: error.message, canRetry: false, stops: "photo" };

  const { status, message: reason } = toApiError(error);
  switch (status) {
    case 400:
    case 413:
      return { reason, canRetry: false, stops: "photo" };
    case 404:
      return { reason, canRetry: false, stops: "album" };
    case 409:
      return { reason, canRetry: true, stops: "album" };
    case 507:
      return { reason, canRetry: true, stops: "everything" };
    default:
      return { reason, canRetry: true, stops: "photo" };
  }
};
