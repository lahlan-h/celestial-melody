import type { ReactNode } from "react";

import styles from "./RowSymbol.module.css";

const Star = ({ x, y, reach }: { x: number; y: number; reach: number }) => (
  <path
    className={styles.star}
    d={`M${x} ${y - reach}Q${x} ${y} ${x + reach} ${y}Q${x} ${y} ${x} ${y + reach}Q${x} ${y} ${x - reach} ${y}Q${x} ${y} ${x} ${y - reach}Z`}
  />
);

// In the hand of the owner's five icons: a thick line on a disc, and a pale star
const SYMBOLS = {
  planets: (
    <>
      <path d="M15.8 2.9A10 10 0 1 0 21.4 8.6" />
      <path d="M8.2 16A5.5 5.5 0 1 0 6.6 11" />
      <circle className={styles.solid} cx="12" cy="12" r="2.1" />
      <circle className={styles.star} cx="19" cy="5" r="2.7" />
      <circle className={styles.star} cx="7" cy="13.7" r="1.9" />
    </>
  ),
  forest: (
    <>
      <path d="M2.8 12.5C3 6.8 7 3 12 3s9 3.8 9.2 9.5c-5.8 1.7-12.6 1.7-18.4 0z" />
      <path d="M9.6 14c.2 2.7-.2 4.6-1.1 7h7c-.9-2.4-1.3-4.3-1.1-7" />
      <circle className={styles.star} cx="9" cy="8.6" r="1.9" />
      <circle className={styles.star} cx="15.2" cy="9.2" r="1.5" />
    </>
  ),
  garden: (
    <>
      <path d="M12 21.5v-9M12 18.5c-3.6.3-5.6-1.3-6.3-4.3 3.6-.3 5.6 1.3 6.3 4.3zM12 20c3 .1 4.8-1.2 5.5-3.8-3-.1-4.8 1.2-5.5 3.8z" />
      <circle cx="12" cy="7.5" r="4.9" />
      <circle className={styles.star} cx="12" cy="7.5" r="2.3" />
    </>
  ),
  photos: (
    <>
      <rect x="3" y="4.5" width="18" height="15" rx="3" />
      <path d="M4 17l5-5 4 4 2.5-2.5L20 17" />
      <Star x={15.7} y={9} reach={3.2} />
    </>
  ),
  schedule: (
    <>
      <circle cx="12" cy="12" r="9.5" />
      <path d="M12 6.5V12l3.6 2.2" />
    </>
  ),
  "special-days": (
    <>
      <rect x="3" y="4.5" width="18" height="16.5" rx="3" />
      <path d="M8 2v4M16 2v4M3.5 9.5h17" />
      <Star x={12} y={15.2} reach={4.6} />
    </>
  ),
  place: (
    <>
      <path d="M12 22c4.5-5 7-8.6 7-12A7 7 0 0 0 5 10c0 3.4 2.5 7 7 12z" />
      <circle className={styles.star} cx="12" cy="10" r="2.9" />
    </>
  ),
  theme: (
    <>
      <circle cx="12" cy="12" r="9" />
      <path className={styles.solid} d="M12 3a9 9 0 0 1 0 18z" />
    </>
  ),
  device: (
    <>
      <rect x="2.5" y="2.5" width="19" height="19" rx="3.5" />
      <g className={styles.solid}>
        <circle cx="8" cy="8" r="1.3" />
        <circle cx="16" cy="8" r="1.3" />
        <circle cx="8" cy="16" r="1.3" />
        <circle cx="16" cy="16" r="1.3" />
        <circle cx="12" cy="16" r="1.3" />
        <circle cx="8" cy="12" r="1.3" />
      </g>
      <Star x={13.6} y={11} reach={3.6} />
    </>
  ),
  preview: (
    <>
      <path d="M1.5 12S5.5 5 12 5s10.5 7 10.5 7-4 7-10.5 7S1.5 12 1.5 12z" />
      <circle className={styles.star} cx="12" cy="12" r="3.2" />
    </>
  ),
} satisfies Record<string, ReactNode>;

export type SymbolName = keyof typeof SYMBOLS;

/** The picture beside a row of Settings that has none of the owner's icons. */
const RowSymbol = ({ name }: { name: SymbolName }) => (
  <svg className={styles.symbol} viewBox="0 0 24 24" aria-hidden="true">
    {SYMBOLS[name]}
  </svg>
);

export default RowSymbol;
