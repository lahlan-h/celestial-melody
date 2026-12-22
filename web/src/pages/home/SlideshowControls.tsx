import type { SlideshowAction } from "../../api/types";
import styles from "./SlideshowControls.module.css";

const SIGNS: Record<SlideshowAction, string> = {
  previous: "M4 5h2.6v14H4zM20 5v14L8.4 12z",
  pause: "M6 5h4v14H6zM14 5h4v14h-4z",
  resume: "M6 4l14 8-14 8z",
  next: "M17.4 5H20v14h-2.6zM4 5v14l11.6-7z",
};

const NAMES: Record<SlideshowAction, string> = {
  previous: "Previous photo",
  pause: "Pause",
  resume: "Resume",
  next: "Next photo",
};

interface SlideshowControlsProps {
  isPaused: boolean;
  steer: (action: SlideshowAction) => void;
  disabled: boolean;
}

/** Steps through the photos on the panel. */
const SlideshowControls = ({ isPaused, steer, disabled }: SlideshowControlsProps) => (
  <div className={styles.controls} role="group" aria-label="Slideshow">
    {(["previous", isPaused ? "resume" : "pause", "next"] as const).map((action, place) => (
      // By its place, so that the focus stays on the middle one when it changes
      <button
        key={place}
        type="button"
        className={styles.button}
        aria-label={NAMES[action]}
        disabled={disabled}
        onClick={() => steer(action)}
      >
        <svg className={styles.sign} viewBox="0 0 24 24" aria-hidden="true">
          <path d={SIGNS[action]} />
        </svg>
      </button>
    ))}
  </div>
);

export default SlideshowControls;
