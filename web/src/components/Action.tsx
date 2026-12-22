import styles from "./Action.module.css";

interface ActionProps {
  text: string;
  /** What a tap does, or where it goes. */
  action: (() => void) | { href: string };
  isDestructive?: boolean;
  disabled?: boolean;
}

/** A line of a Group that does something when tapped. */
const Action = ({ text, action, isDestructive = false, disabled = false }: ActionProps) => {
  const className = isDestructive ? `${styles.action} ${styles.destructive}` : styles.action;

  return typeof action === "function" ? (
    <button type="button" className={className} disabled={disabled} onClick={action}>
      {text}
    </button>
  ) : (
    <a className={className} href={action.href}>
      {text}
    </a>
  );
};

export default Action;
