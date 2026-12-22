import styles from "./Buttons.module.css";

interface PrimaryButtonProps {
  text: string;
  /** What a tap does. Left out for a button that submits the form it is in. */
  action?: () => void;
  disabled?: boolean;
  /** Shown instead of the text, with the button disabled, while the display is working on it. */
  busyText?: string;
  isBusy?: boolean;
}

/** The one main thing to do on a page or a sheet. It is as wide as its place, or shares it in Actions. */
const PrimaryButton = ({ text, action, disabled = false, busyText = text, isBusy = false }: PrimaryButtonProps) => (
  <button
    type={action ? "button" : "submit"}
    className={styles.primary}
    disabled={disabled || isBusy}
    aria-busy={isBusy}
    onClick={action}
  >
    {isBusy ? busyText : text}
  </button>
);

export default PrimaryButton;
