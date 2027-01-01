import { useEffect } from "react";

import { useSettingsPoll } from "./api/settings";
import { StatusProvider, useStatus } from "./api/status";
import Dial from "./components/Dial";
import Frame from "./components/Frame";
import SheetHost from "./components/SheetHost";
import { useGate } from "./gateActions";
import PageStage from "./motion/PageStage";
import Books from "./pages/books";
import Home from "./pages/home";
import Photos from "./pages/photos";
import Settings from "./pages/settings";
import Weather from "./pages/weather";
import { useRoute, type PageName, type Route } from "./router/router";
import { useSheets } from "./router/sheets";
import { findSheet } from "./sheets";

/** What a page is given: the rest of its address. */
export type PageProps = Pick<Route, "detail" | "mode" | "query">;

const PAGE_COMPONENTS: Record<PageName, (props: PageProps) => React.ReactNode> = {
  home: Home,
  books: Books,
  photos: Photos,
  weather: Weather,
  settings: Settings,
};

interface ShellProps {
  /** Told the version of every status, so that a page left open notices that the display was updated. */
  onVersion: (version: string) => void;
}

/** The app behind the gates: one page at a time above the dial, and the sheets that slide over it. */
const Shell = ({ onVersion }: ShellProps) => {
  const route = useRoute();
  const isCovered = useSheets().length > 0;

  return (
    <StatusProvider>
      <RestartWatch onVersion={onVersion} />
      <SettingsWatch />
      <Frame isCovered={isCovered} navigation={<Navigation />}>
        <PageStage route={route}>
          {({ page, detail, mode, query }) => {
            const PageComponent = PAGE_COMPONENTS[page];
            return <PageComponent detail={detail} mode={mode} query={query} />;
          }}
        </PageStage>
      </Frame>
      <SheetHost findSheet={findSheet} />
    </StatusProvider>
  );
};

const Navigation = () => {
  const updater = useStatus().data?.updater.status;
  return <Dial hasUpdate={updater?.phase === "idle" && updater.available !== null} />;
};

/** Asks for the settings on its own, so that the page is not drawn again with every answer. */
const SettingsWatch = () => {
  useSettingsPoll();
  return null;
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
