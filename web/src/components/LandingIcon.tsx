import type { IconName } from "../theme/icons";
import ThemedIcon from "./ThemedIcon";
import styles from "./LandingIcon.module.css";

const LANDING_SIZE = 125;

/** The large icon at the top of a page that has one. */
const LandingIcon = ({ name, alt }: { name: IconName; alt: string }) => (
  <div className={styles.landing}>
    <ThemedIcon name={name} alt={alt} size={LANDING_SIZE} />
  </div>
);

export default LandingIcon;
