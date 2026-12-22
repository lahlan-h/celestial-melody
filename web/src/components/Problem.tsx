import styles from "./Words.module.css";

/**
 * Why something the owner just did was turned down, next to what they did it with. Render it always, with "" while
 * nothing is wrong: a screen reader only reads out what changes inside it.
 */
const Problem = ({ text }: { text: string }) => (
  <p className={styles.problem} role="alert">
    {text}
  </p>
);

export default Problem;
