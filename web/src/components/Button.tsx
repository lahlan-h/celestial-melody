import styles from "./Button.module.css";

interface ButtonProps {
  text: string;
  /** What a tap does. Left out for a button that submits a form. */
  action?: () => void;
  /** The id of the form this button submits, which may be elsewhere on the page. */
  form?: string;
  /** "primary" once a page, "plain" for the choice beside it, "danger" for what cannot be undone. */
  tone?: "primary" | "plain" | "danger";
  disabled?: boolean;
  /** Shown instead of the text, with the button disabled, while the display is working on it. */
  busyText?: string;
  isBusy?: boolean;
}

/** A full-width action button. */
const Button = ({
  text,
  action,
  form,
  tone = "primary",
  disabled = false,
  busyText = text,
  isBusy = false,
}: ButtonProps) => (
  <button
    type={form ? "submit" : "button"}
    form={form}
    className={`${styles.button} ${styles[tone]}`}
    disabled={disabled || isBusy}
    aria-busy={isBusy}
    onClick={action}
  >
    {isBusy ? busyText : text}
  </button>
);

export default Button;
