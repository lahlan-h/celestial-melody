import { traceStar } from "./tracing";
import styles from "./Star.module.css";

const OUTLINE = traceStar(9.5, 0.25);

interface StarProps {
  className?: string;
  /** Read out by a screen reader. Left out where the words beside it say it. */
  label?: string;
}

/** The dashboard's mark: something new, or something chosen. */
const Star = ({ className = "", label }: StarProps) => (
  <svg
    className={`${styles.star} ${className}`}
    viewBox="-10 -10 20 20"
    role={label ? "img" : undefined}
    aria-label={label}
    aria-hidden={label ? undefined : true}
  >
    <path d={OUTLINE} />
  </svg>
);

export default Star;
