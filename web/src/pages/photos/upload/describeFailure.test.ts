import { expect, test } from "vitest";

import { ApiError } from "../../../api/client";
import { describeFailure } from "./describeFailure";
import { PhotoError } from "./preparePhoto";

test.each([
  ["a photo the phone cannot open", new PhotoError("Can't open."), "Can't open.", false, "photo"],
  ["a photo the display cannot read", new ApiError("Damaged.", 400), "Damaged.", false, "photo"],
  ["a photo over the size limit", new ApiError("Too large.", 413), "Too large.", false, "photo"],
  ["an album that was deleted", new ApiError("Gone.", 404), "Gone.", false, "album"],
  ["a full album", new ApiError("Album full.", 409), "Album full.", true, "album"],
  ["a full card", new ApiError("Card full.", 507), "Card full.", true, "everything"],
  ["a display that failed", new ApiError("Couldn't save.", 500), "Couldn't save.", true, "photo"],
])("%s", (_, error, reason, canRetry, stops) => {
  expect(describeFailure(error)).toEqual({ reason, canRetry, stops });
});
