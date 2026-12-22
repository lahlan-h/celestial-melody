import { useMemo } from "react";

import type { Settings, Status } from "../../api/types";

/**
 * The version for the pictures that the display draws of its screens and widgets: a new one whenever a setting that
 * shows in them has changed, and every minute, because the time is in the pictures. It takes the settings as the
 * display answered them: a picture asked for any sooner would be drawn from the settings before the change.
 */
export const usePictureVersion = (answered: Settings | undefined, time: Status["time"] | undefined): number => {
  const minute = time?.now.slice(0, 16);
  const drawn = JSON.stringify([answered?.planets, answered?.photos, answered?.clock, answered?.weather]);
  return useMemo(() => Date.now(), [drawn, minute]);
};
