import { useState } from "react";

import type { DisplayStatus, Settings, SlideshowAction } from "../../api/types";
import TextButton from "../../components/TextButton";
import { navigate } from "../../router/router";
import { openSheet } from "../../router/sheets";
import { findLayout } from "./sentence";
import SlideshowControls from "./SlideshowControls";

interface PictureActionProps {
  display: DisplayStatus;
  settings: Settings;
  isOn: boolean;
  hasPhotos: boolean;
  /** Albums are chosen that have no photos yet. */
  hasEmptyAlbums: boolean;
  steerSlideshow: (action: SlideshowAction) => void;
  stopTestPattern: () => Promise<unknown>;
  stopPiece: () => Promise<unknown>;
}

/** Under the picture: the one more thing to do with what is on it. */
const PictureAction = ({
  display,
  settings,
  isOn,
  hasPhotos,
  hasEmptyAlbums,
  steerSlideshow,
  stopTestPattern,
  stopPiece,
}: PictureActionProps) => {
  const [isStopping, setIsStopping] = useState(false);

  // It goes away by itself, and nothing else can be done with it
  if (display.showing === "setup") return null;
  if (display.showing === "test" || display.showing === "special") {
    const isPiece = display.showing === "special";
    const stop = async () => {
      setIsStopping(true);
      await (isPiece ? stopPiece() : stopTestPattern());
      setIsStopping(false);
    };
    return (
      <TextButton
        text={isPiece ? "Stop" : "Stop the test pattern"}
        label={isPiece ? "Stop the surprise" : undefined}
        busyText="Stopping…"
        isBusy={isStopping}
        action={() => void stop()}
      />
    );
  }

  switch (findLayout(display)) {
    case "planets":
      return <TextButton text="Corners and orbits" action={() => openSheet("planets")} />;
    case "weather":
      return settings.weather.place ? (
        <TextButton text="See the forecast" action={() => navigate("weather")} />
      ) : (
        <TextButton text="Choose a place" action={() => openSheet("place")} />
      );
    case "forest":
      return <TextButton text="Forest and clock" action={() => openSheet("forest")} />;
    case "garden":
      return <TextButton text="See your books" action={() => navigate("books")} />;
    case "photos":
      if (hasPhotos) return <SlideshowControls isPaused={display.paused} steer={steerSlideshow} disabled={!isOn} />;
      return hasEmptyAlbums ? (
        <TextButton text="Add photos" action={() => navigate("photos")} />
      ) : (
        <TextButton text="Choose albums" action={() => openSheet("albums")} />
      );
    case "now-playing":
      return <TextButton text="Music settings" action={() => openSheet("spotify")} />;
  }
};

export default PictureAction;
