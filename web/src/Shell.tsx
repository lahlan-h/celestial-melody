import { useEffect } from "react";

import { StatusProvider, useStatus } from "./api/status";
import Screen from "./components/Screen";
import TabBar from "./components/TabBar";
import { useGate } from "./gateActions";
import PageTransition from "./motion/PageTransition";
import Home from "./pages/home";
import Photos from "./pages/photos";
import Settings from "./pages/settings";
import Weather from "./pages/weather";
import { toHref, useRoute, type PageName, type Route } from "./router/router";

/** What a page is given: the rest of its address. */
export type PageProps = Pick<Route, "detail" | "query">;

const PAGE_COMPONENTS: Record<PageName, (props: PageProps) => React.ReactNode> = {
  home: Home,
  photos: Photos,
  weather: Weather,
  settings: Settings,
};

interface ShellProps {
  /** Told the version of every status, so that a page left open notices that the display was updated. */
  onVersion: (version: string) => void;
}

/** The app behind the gates: one page at a time, above the tab bar. */
const Shell = ({ onVersion }: ShellProps) => {
  const { page, detail, query } = useRoute();
  const PageComponent = PAGE_COMPONENTS[page];

  return (
    <StatusProvider>
      <RestartWatch onVersion={onVersion} />
      <Screen tabBar={<TabBar page={page} />}>
        <PageTransition address={toHref(page, detail ?? undefined)}>
          <PageComponent detail={detail} query={query} />
        </PageTransition>
      </Screen>
    </StatusProvider>
  );
};

/** Tells the gates that the display is about to restart, whichever page is open and whoever started it. */
const RestartWatch = ({ onVersion }: ShellProps) => {
  const { data: status } = useStatus();
  const { expectRestart } = useGate();
  const phase = status?.updater.status?.phase ?? "idle";
  const isUpdating = phase !== "idle" && phase !== "checking";

  useEffect(() => {
    if (status) onVersion(status.version);
  }, [status, onVersion]);

  // At every status, so that the time allowed counts from the last one
  useEffect(() => {
    if (isUpdating) expectRestart();
  }, [status, isUpdating, expectRestart]);

  return null;
};

export default Shell;
