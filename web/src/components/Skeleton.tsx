import type { CSSProperties } from "react";

import styles from "./Skeleton.module.css";

interface SkeletonProps {
  /** How many rows of a Group are on their way. */
  rows?: number;
  /** Or one block in the shape of what is on its way, such as "1 / 1" for a photo. */
  shape?: CSSProperties["aspectRatio"];
}

/** Holds the place of something that is loading, at its size, so that nothing jumps when it arrives. */
const Skeleton = ({ rows = 1, shape }: SkeletonProps) =>
  shape ? (
    <div className={styles.block} style={{ aspectRatio: shape }} />
  ) : (
    <>
      {Array.from({ length: rows }, (_, row) => (
        <div key={row} className={styles.row}>
          <span className={styles.bar} />
          <span className={styles.bar} />
        </div>
      ))}
    </>
  );

export default Skeleton;
