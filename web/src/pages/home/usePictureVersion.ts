import { useMemo } from "react";

import type { Books, Settings, Status } from "../../api/types";

/**
 * The version for the pictures that the display draws of its screens and widgets: a new one whenever a setting that
 * shows in them has changed, and every minute, because the time is in the pictures. It takes the settings as the
 * display answered them: a picture asked for any sooner would be drawn from the settings before the change. Where
 * widgets of the books are in the pictures, it takes the books as well, which those count.
 */
export const usePictureVersion = (
  answered: Settings | undefined,
  time: Status["time"] | undefined,
  books?: Books,
): number => {
  const minute = time?.now.slice(0, 16);
  const { planets, forest, photos, clock, weather } = answered ?? {};
  const counted = books && [books.year, books.target, books.read.length, books.reading.length];
  const drawn = JSON.stringify([planets, forest, photos, clock, weather, counted]);
  return useMemo(() => Date.now(), [drawn, minute]);
};
