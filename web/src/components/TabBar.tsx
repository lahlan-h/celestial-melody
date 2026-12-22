import { PAGES, toHref, type PageName } from "../router/router";
import styles from "./TabBar.module.css";

const TAB_NAMES: Record<PageName, string> = {
  home: "Home",
  photos: "Photos",
  weather: "Weather",
  settings: "Settings",
};

/** The way between the four pages, at the foot of the screen. */
const TabBar = ({ page }: { page: PageName }) => (
  <nav className={styles.bar} aria-label="Pages">
    <div className={styles.tabs}>
      {PAGES.map((each) => (
        <a key={each} className={styles.tab} href={toHref(each)} aria-current={each === page ? "page" : undefined}>
          {TAB_NAMES[each]}
        </a>
      ))}
    </div>
  </nav>
);

export default TabBar;
