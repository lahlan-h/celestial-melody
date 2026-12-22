import { useState } from "react";

import { send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { DisplayStatus, SlideshowAction } from "../../api/types";
import { notifyError } from "../../components/Toasts";
import Button from "../../components/Button";
import styles from "./SlideshowControls.module.css";

/** Steps through the slideshow. Shown only while photos are on the panel. */
const SlideshowControls = ({ display }: { display: DisplayStatus }) => {
  const status = useStatus();
  const [underWay, setUnderWay] = useState<SlideshowAction | null>(null);
  if (display.showing !== "photos" && display.showing !== "photos-info") return null;

  const act = async (action: SlideshowAction) => {
    setUnderWay(action);
    try {
      const answer = await send<DisplayStatus>("POST", "/api/display/slideshow", { action });
      status.change((before) => ({ ...before, display: answer }));
    } catch (error) {
      notifyError(toApiError(error));
    } finally {
      setUnderWay(null);
    }
  };

  const isBusy = underWay !== null;
  return (
    <div className={styles.controls} role="group" aria-label="Slideshow">
      <Button tone="plain" text="Previous" isBusy={isBusy} action={() => act("previous")} />
      {display.paused ? (
        <Button text="Resume" isBusy={isBusy} action={() => act("resume")} />
      ) : (
        <Button tone="plain" text="Pause" isBusy={isBusy} action={() => act("pause")} />
      )}
      <Button tone="plain" text="Next" isBusy={isBusy} action={() => act("next")} />
    </div>
  );
};

export default SlideshowControls;
