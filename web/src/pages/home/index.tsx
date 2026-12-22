import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { Spotify, Status } from "../../api/types";
import { useResource } from "../../api/useResource";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import Page from "../../components/Page";
import ResourceView from "../../components/ResourceView";
import Skeleton from "../../components/Skeleton";
import DeviceDetails from "../../display/DeviceDetails";
import { describeShowing } from "../../display/describeShowing";
import AlbumsInRotation from "./AlbumsInRotation";
import DisplayNotices from "./DisplayNotices";
import LedPreview from "./LedPreview";
import QuickControls from "./QuickControls";
import SlideshowControls from "./SlideshowControls";
import styles from "./Home.module.css";

const SPOTIFY_POLL_MS = 5_000;

const Home = () => {
  const status = useStatus();
  const settings = useSettings();
  const isPlaying = status.data?.display.showing === "now-playing";
  const spotify = useResource<Spotify>(isPlaying ? "/api/spotify" : null, { pollMs: SPOTIFY_POLL_MS });

  const showing =
    status.data && describeShowing(status.data, settings.data, isPlaying ? spotify.data?.playing : undefined);

  return (
    <Page isWide>
      <div className={styles.columns}>
        <div className={styles.panel}>
          <LedPreview description={showing?.title ?? "loading"} />
          <Heading title={showing?.title ?? "Home"} blurb={showing?.reason ?? "Asking the display…"} />
          {status.data && <SlideshowControls display={status.data.display} />}
        </div>

        <div className={styles.controls}>
          {status.data && <DisplayNotices status={status.data} />}
          <QuickControls settings={settings} status={status.data} />
          <AlbumsInRotation />
          <ResourceView<Status>
            resource={status}
            errorTitle="Couldn't load the display's details"
            skeleton={
              <Group title="Device">
                <Skeleton rows={5} />
              </Group>
            }
          >
            {(loaded) => <DeviceDetails status={loaded} />}
          </ResourceView>
        </div>
      </div>
    </Page>
  );
};

export default Home;
