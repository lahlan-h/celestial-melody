import styles from "./Step.module.css";

/** One numbered line of a Group that explains what happens next. */
const Step = ({ number, text }: { number: number; text: string }) => (
  <div className={styles.step}>
    <span className={styles.number}>{number}</span>
    <span>{text}</span>
  </div>
);

export default Step;
