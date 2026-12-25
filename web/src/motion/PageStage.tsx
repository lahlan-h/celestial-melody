import { Fragment, useEffect, useLayoutEffect, useRef, useState } from "react";
import type { ReactNode } from "react";

import { dropMessage } from "../messages";
import { PAGE_NAMES, PAGES, toHref, type PageName, type Route } from "../router/router";
import { cancelFlyBy } from "./flyBy";
import { prefersReducedMotion } from "./reducedMotion";
import { fadeIn, LEAVING_MS, raiseLines, tunePages } from "./tuning";
import styles from "./PageStage.module.css";

interface PageStageProps {
  route: Route;
  children: (route: Route) => ReactNode;
}

/** The one place every page change passes through. The old page stays until it has been tuned away. */
const PageStage = ({ route, children }: PageStageProps) => {
  const [shown, setShown] = useState<{ current: Route; leaving: Route | null }>({ current: route, leaving: null });
  const sections = useRef<Partial<Record<PageName, HTMLElement | null>>>({});
  const before = useRef(route);

  if (route !== shown.current) {
    const isAnotherPage = route.page !== shown.current.page;
    setShown({ current: route, leaving: isAnotherPage && !prefersReducedMotion() ? shown.current : null });
  }

  useLayoutEffect(() => {
    const { page, detail } = before.current;
    before.current = route;
    if (page === route.page && detail === route.detail) return;

    cancelFlyBy();
    if (page !== route.page) dropMessage();
    window.scrollTo(0, 0);
    const section = sections.current[route.page]!;
    // A screen reader starts reading the new page rather than staying on the link that led to it
    section.focus({ preventScroll: true });
    if (prefersReducedMotion()) {
      fadeIn(section);
    } else if (page === route.page) {
      raiseLines(section);
    } else {
      const leaving = sections.current[page];
      if (leaving) tunePages(leaving, section, Math.sign(PAGES.indexOf(route.page) - PAGES.indexOf(page)));
    }
  }, [route]);

  const { leaving } = shown;
  useEffect(() => {
    if (leaving === null) return;
    const gone = setTimeout(() => setShown((now) => ({ ...now, leaving: null })), LEAVING_MS);
    return () => clearTimeout(gone);
  }, [leaving]);

  return (
    <div className={styles.stage}>
      {PAGES.map((page) => {
        const isCurrent = route.page === page;
        const address = isCurrent ? route : leaving?.page === page ? leaving : null;
        return (
          address && (
            <section
              key={page}
              ref={(section) => {
                sections.current[page] = section;
              }}
              className={isCurrent ? `${styles.page} ${styles.current}` : styles.page}
              aria-label={PAGE_NAMES[page]}
              tabIndex={-1}
              inert={!isCurrent}
            >
              {/* Another album is another page, with nothing left over from the one before */}
              <Fragment key={toHref(page, address.detail ?? undefined)}>{children(address)}</Fragment>
            </section>
          )
        );
      })}
    </div>
  );
};

export default PageStage;
