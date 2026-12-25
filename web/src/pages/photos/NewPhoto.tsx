import { useEffect, useState } from "react";

import { MOON_RADIUS, traceMoon } from "../../components/tracing";
import type { Upload } from "./upload/queue";
import styles from "./NewPhoto.module.css";

/** How full the Moon over a photo is. Nobody can say how much of one has been sent, only that it is under way. */
const MOON_PHASES: Record<Upload["state"], number> = {
  waiting: 0,
  preparing: 0.15,
  held: 0.15,
  sending: 0.5,
  added: 1,
  failed: 0,
};

/** A photo on its way: dim under a Moon until the display has it. */
const NewPhoto = ({ jpeg, state }: { jpeg: Blob; state: Upload["state"] }) => {
  const [address, setAddress] = useState<string>();

  useEffect(() => {
    const made = URL.createObjectURL(jpeg);
    setAddress(made);
    return () => URL.revokeObjectURL(made);
  }, [jpeg]);

  return (
    <li className={styles.photo} data-added={state === "added"}>
      {address && <img className={styles.picture} src={address} alt="" />}
      <svg className={styles.moon} viewBox="-22 -22 44 44" aria-hidden="true">
        <circle className={styles.night} r={MOON_RADIUS} />
        <path className={styles.lit} d={traceMoon(MOON_PHASES[state])} />
      </svg>
    </li>
  );
};

export default NewPhoto;
