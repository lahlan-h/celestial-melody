import type { CSSProperties } from "react";

import styles from "./Placeholder.module.css";

type PlaceholderProps =
  /** The two lines of a page's sentence. */
  | { kind: "sentence" }
  | { kind: "rows"; count: number }
  /** One picture in its own shape, such as "1 / 1". */
  | { kind: "picture"; shape: CSSProperties["aspectRatio"] };

/** Holds the place of something that is loading, at its size, so that nothing jumps when it arrives. */
const Placeholder = (props: PlaceholderProps) => {
  if (props.kind === "picture") {
    return <div className={`${styles.block} ${styles.picture}`} style={{ aspectRatio: props.shape }} />;
  }
  const count = props.kind === "rows" ? props.count : 2;
  const shape = props.kind === "rows" ? styles.row : styles.sentence;
  return Array.from({ length: count }, (_, line) => <div key={line} className={`${styles.block} ${shape}`} />);
};

export default Placeholder;
