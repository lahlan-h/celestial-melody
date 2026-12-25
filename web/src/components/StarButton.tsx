import Star from "./Star";
import styles from "./StarButton.module.css";

interface StarButtonProps {
  text: string;
  /** For a screen reader, where the text alone does not say enough. */
  label?: string;
  /** Where the star stands: "beside" its words in a list of choices, "above" them at the end of a row. */
  star: "beside" | "above";
  isChosen: boolean;
  action: () => void;
  disabled?: boolean;
}

/** One of several things of which any number can be chosen, such as the albums. The chosen ones have a full star. */
const StarButton = ({ text, label, star, isChosen, action, disabled = false }: StarButtonProps) => (
  <button
    type="button"
    className={styles[star]}
    aria-pressed={isChosen}
    aria-label={label}
    disabled={disabled}
    onClick={action}
  >
    <Star className={styles.star} />
    {text}
  </button>
);

export default StarButton;
