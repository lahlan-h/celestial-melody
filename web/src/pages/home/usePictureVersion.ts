import { useMemo } from "react";

import type { Settings, Status } from "../../api/types";

/**
 * The version for the pictures that the display draws of its screens and widgets: a new one whenever the settings
 * have changed or been answered, and every minute, because the time is in the pictures.
 */
export const usePictureVersion = (settings: Settings | undefined, time: Status["time"] | undefined): number => {
  const minute = time?.now.slice(0, 16);
  return useMemo(() => Date.now(), [settings, minute]);
};
