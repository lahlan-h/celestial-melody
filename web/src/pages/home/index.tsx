import { useRef, useState } from "react";

import { toApiError } from "../../api/client";
import { toScreenPicture, useDisplayActions } from "../../api/display";
import { useSettings } from "../../api/settings";
import { useFollowPanel, useStatus } from "../../api/status";
import type { Album, DisplayStatus, Layout, Settings, Spotify, Status, Weather } from "../../api/types";
import { useResource } from "../../api/useResource";
import LivePicture from "../../components/LivePicture";
import MoonSlider from "../../components/MoonSlider";
import Note from "../../components/Note";
import PictureButton from "../../components/PictureButton";
import Placeholder from "../../components/Placeholder";
import Switch from "../../components/Switch";
import WhenLoaded from "../../components/WhenLoaded";
import Word from "../../components/Word";
import { isDisplayOn } from "../../display/showing";
import { findTrouble } from "../../display/trouble";
import { LAYOUT_NAMES, LAYOUT_PHRASES, LAYOUTS } from "../../display/options";
import { notify, notifyError } from "../../messages";
import { openSheet } from "../../router/sheets";
import { ICONS } from "../../theme/icons";
import { WEATHER_PATH } from "../weather/weatherReport";
import HomeSentence from "./HomeSentence";
import PictureAction from "./PictureAction";
import { describeHome, findLayout } from "./sentence";
import { describeTrouble } from "./trouble";
import { usePictureVersion } from "./usePictureVersion";
import styles from "./Home.module.css";

const SPOTIFY_POLL_MS = 5_000;
// Weather that has just been asked for arrives within seconds
const WEATHER_POLL_MS = 10_000;
const COOLING = "It needs to cool down first";

/** What the panel shows, for someone who cannot see the picture. */
const PICTURE_WORDS: Record<DisplayStatus["showing"], string> = {
  ...LAYOUT_PHRASES,
  off: "off",
  setup: "a QR code",
  test: "a test pattern",
  special: "a surprise",
};

/** What was just asked of the display, which its controls show until the status can be believed again. */
interface Asked {
  isOn: boolean;
  layout?: Layout;
  brightness?: number;
}

const Home = () => {
  const settings = useSettings();
  const status = useStatus();
  const placeholder = (
    <div className={styles.waiting}>
      <Placeholder kind="picture" shape="1 / 1" />
    </div>
  );

  return (
    <WhenLoaded resource={settings} failure="The settings couldn't be loaded." placeholder={placeholder}>
      {(chosen) => (
        <WhenLoaded resource={status} failure="The display didn't say what it shows." placeholder={placeholder}>
          {(now) => <Controls settings={chosen} status={now} />}
        </WhenLoaded>
      )}
    </WhenLoaded>
  );
};

const Controls = ({ settings, status }: { settings: Settings; status: Status }) => {
  const { display, time } = status;
  const { change, answered, refresh: refreshSettings } = useSettings();
  const followPanel = useFollowPanel();
  const { showLayout, steerSlideshow, stopPiece } = useDisplayActions();
  const albums = useResource<Album[]>("/api/albums").data;
  const isMusicShowing = display.showing === "now-playing";
  const spotify = useResource<Spotify>(isMusicShowing ? "/api/spotify" : null, { pollMs: SPOTIFY_POLL_MS }).data;
  const isWeatherShowing = display.showing === "weather" && settings.weather.place !== null;
  const weather = useResource<Weather>(isWeatherShowing ? WEATHER_PATH : null, { pollMs: WEATHER_POLL_MS }).data;
  const version = usePictureVersion(answered, time);

  const [asked, setAsked] = useState<Asked | null>(null);
  const latestAsked = useRef<Asked | null>(null);
  // Of a Moon that is put back where it was nothing more is heard, so it only counts over the value it was drawn from
  const [dragged, setDragged] = useState<{ from: number; to: number } | null>(null);
  const brightness = asked?.brightness ?? display.brightness;

  const isOn = asked?.isOn ?? isDisplayOn(display, settings) ?? true;
  const chosenAlbums = albums?.filter((album) => album.in_rotation);
  const albumNames = chosenAlbums?.filter((album) => album.photo_count > 0).map(({ name }) => name);
  const emptyAlbumNames = chosenAlbums?.filter((album) => album.photo_count === 0).map(({ name }) => name);
  const isWithoutPhotos = display.because === "no-photos" || albumNames?.length === 0;

  /** Asks something of the display, and shows it as done until the status says so too. */
  const ask = async (wanted: Asked, act: () => Promise<unknown>) => {
    latestAsked.current = wanted;
    setAsked(wanted);
    await act();
    // Something asked meanwhile is waited for by its own call
    if (latestAsked.current === wanted) setAsked(null);
  };

  const switchTo = (wanted: boolean) => {
    if (display.because === "heat") {
      notify(COOLING);
      return;
    }
    void ask({ isOn: wanted }, async () => {
      // A test pattern shines on a display that is switched off too
      await change(wanted ? { power: "on" } : { power: "off", test_pattern: "" });
      await followPanel();
    });
  };

  const setBrightness = (chosen: number) => {
    setDragged(null);
    void ask({ ...asked, isOn, brightness: chosen }, async () => {
      await change({ brightness: chosen });
      await followPanel();
    });
  };

  /** Says why the screen that was chosen is not to be seen yet. */
  const explainWait = (layout: Layout) => {
    const name = LAYOUT_NAMES[layout];
    const isMusicHolding =
      display.because === "music" || (isMusicShowing && settings.music.takes_over && spotify?.playing?.is_playing);
    if (display.because === "heat") notify(COOLING);
    else if (isMusicHolding && layout !== "now-playing") notify(`${name} will show when the music stops`);
  };

  const choose = (layout: Layout) => {
    void ask({ isOn: display.because !== "heat", layout }, async () => {
      // A test pattern covers every screen until it is stopped
      if (display.showing === "test" && !(await change({ test_pattern: "" }))) return;
      try {
        await showLayout(layout);
        explainWait(layout);
      } catch (error) {
        notifyError(toApiError(error));
        // A display whose memory card has failed shows the screen all the same
        await Promise.all([refreshSettings(), followPanel()]);
      }
    });
  };

  const toPicture = (layout: Layout): string => {
    if (layout === "now-playing") {
      const { title = "", artist = "" } = spotify?.playing ?? {};
      return toScreenPicture(layout, `${version}-${title}-${artist}`);
    }
    if (layout !== "photos") return toScreenPicture(layout, version);
    // The display has no picture of photos that are not there. Behind it is the black of the panel.
    if (isWithoutPhotos) return ICONS["celestial-melody"].dark;
    return toScreenPicture(layout, `${version}-${display.photo?.id ?? ""}`);
  };

  const trouble = describeTrouble(status, settings);
  const isCardToMend = findTrouble(status) === "read-only";
  const layoutOnShow = asked?.layout ?? findLayout(display);

  return (
    <div className={styles.home}>
      <HomeSentence parts={describeHome({ display, now: time.now, settings, isOn, albumNames, emptyAlbumNames, spotify, weather })} />
      {trouble && (
        <Note isSmall isWarning>
          {trouble}
          {isCardToMend && (
            <>
              {" "}
              <Word action={() => openSheet("mend-card")} stop=".">
                {"Mend\u00a0it"}
              </Word>
            </>
          )}
        </Note>
      )}

      <div className={styles.panel} data-line>
        <LivePicture
          description={PICTURE_WORDS[isOn ? display.between || display.showing : "off"]}
          brightness={dragged?.from === brightness ? dragged.to : brightness}
          isOn={isOn}
        />
      </div>

      <div className={styles.action} data-line>
        <PictureAction
          display={display}
          settings={settings}
          isOn={isOn}
          hasPhotos={!isWithoutPhotos}
          hasEmptyAlbums={(emptyAlbumNames ?? []).length > 0}
          steerSlideshow={(action) =>
            void steerSlideshow(action).catch((error: unknown) => notifyError(toApiError(error)))
          }
          stopTestPattern={() => change({ test_pattern: "" })}
          stopPiece={() => stopPiece().catch((error: unknown) => notifyError(toApiError(error)))}
        />
      </div>

      <div className={styles.screens} role="group" aria-label="What the display shows" data-line>
        {LAYOUTS.map((layout) => (
          <PictureButton
            key={layout}
            shape="screen"
            name={LAYOUT_NAMES[layout]}
            src={toPicture(layout)}
            isChosen={layout === layoutOnShow}
            action={() => choose(layout)}
          />
        ))}
      </div>

      <div className={styles.controls} data-line>
        <div>
          <span className={styles.state} aria-hidden="true">
            {isOn ? "Display on" : "Display off"}
          </span>
          <Switch label="Display" isTipping isOn={isOn} setIsOn={switchTo} />
        </div>
        <div className={styles.brightness}>
          <MoonSlider
            label="Brightness"
            value={brightness}
            setValue={setBrightness}
            onDrag={(to) => setDragged({ from: brightness, to })}
            disabled={!isOn}
          />
        </div>
      </div>
    </div>
  );
};

export default Home;
