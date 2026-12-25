import Chevron from "./Chevron";
import styles from "./Sentence.module.css";

interface WordProps {
  /** The words to underline, such as "10:30 pm". */
  children: string;
  /** Opens what they name. */
  action: () => void;
  /** The full stop or comma that follows, which stays with them at the end of a line. */
  stop?: string;
}

/** Words in a sentence that open what they name. It is no button element, because a button cannot wrap. */
const Word = ({ children, action, stop }: WordProps) => {
  const cut = children.lastIndexOf(" ") + 1;

  return (
    <a
      role="button"
      tabIndex={0}
      className={styles.word}
      data-word
      onClick={action}
      onKeyDown={(event) => {
        if (event.key !== "Enter" && event.key !== " ") return;
        event.preventDefault();
        action();
      }}
    >
      {cut > 0 && <u>{children.slice(0, cut)}</u>}
      <span className={styles.end}>
        <u>{children.slice(cut)}</u>
        {stop && <span className={styles.stop}>{stop}</span>}
        <Chevron className={styles.mark} />
      </span>
    </a>
  );
};

export default Word;
