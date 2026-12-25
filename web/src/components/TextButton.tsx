import styles from "./Buttons.module.css";

interface TextButtonProps {
  text: string;
  action: () => void;
  /** For what takes something away. */
  isDanger?: boolean;
  disabled?: boolean;
  /** Shown instead of the text, with the button disabled, while the display is working on it. */
  busyText?: string;
  isBusy?: boolean;
  /** For a screen reader, where the text alone does not say enough: "Clear birthday" for "Clear". */
  label?: string;
}

/** Anything to do besides the main thing: words that can be tapped. */
const TextButton = ({
  text,
  action,
  isDanger = false,
  disabled = false,
  busyText = text,
  isBusy = false,
  label,
}: TextButtonProps) => (
  <button
    type="button"
    className={isDanger ? `${styles.text} ${styles.danger}` : styles.text}
    disabled={disabled || isBusy}
    aria-busy={isBusy}
    aria-label={label}
    onClick={action}
  >
    {isBusy ? busyText : text}
  </button>
);

export default TextButton;
