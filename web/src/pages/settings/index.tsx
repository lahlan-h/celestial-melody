import { useEffect, useRef } from "react";

import { useStatus } from "../../api/status";
import type { Settings as AllSettings, Spotify, Status, Weather } from "../../api/types";
import { useResource } from "../../api/useResource";
import Note from "../../components/Note";
import OpenRow from "../../components/OpenRow";
import Placeholder from "../../components/Placeholder";
import RowGroup from "../../components/RowGroup";
import RowSymbol from "../../components/RowSymbol";
import Sentence from "../../components/Sentence";
import ThemedIcon from "../../components/ThemedIcon";
import WhenLoaded from "../../components/WhenLoaded";
import Word from "../../components/Word";
import { useGate } from "../../gateActions";
import { findTrouble } from "../../display/trouble";
import { navigate } from "../../router/router";
import { openSheet } from "../../router/sheets";
import type { PageProps } from "../../Shell";
import { useTheme, type ThemeChoice } from "../../theme/useTheme";
import { describeHealth } from "./describeHealth";
import {
  describeCorners,
  describeForest,
  describeGarden,
  describePhotos,
  describePlaceAndUnits,
  describeSchedule,
  describeSoftware,
  describeSpecialDays,
  describeSpotify,
} from "./describeSettings";
import { readUpdateNews } from "./updateState";
import WithSettings from "./WithSettings";

const THEME_NOTES: Record<ThemeChoice, string> = {
  auto: "Follows your phone",
  light: "Always light",
  dark: "Always dark",
};

/** Says how the display is, and that there is something to know about an update. */
const Health = ({ status }: { status: Status }) => {
  const { data: weather } = useResource<Weather>("/api/weather");
  const { sentence, advice } = describeHealth(status, weather);
  const news = readUpdateNews(status.updater);
  const isCardToMend = !status.thermal.panel_off && findTrouble(status) === "read-only";
  const update = <Word action={() => openSheet("software")}>update</Word>;

  return (
    <>
      <Sentence icon="settings" isLive>
        {sentence}
        {news === "ready" && <> An {update} is ready.</>}
        {news === "installing" && <> An {update} is being installed.</>}
        {news === "reverting" && <> It is going back to the version before.</>}
        {news === "failed" && <> But the last {update} didn't install.</>}
      </Sentence>
      {advice && (
        <Note>
          {advice}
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
    </>
  );
};

/** Every setting by its name, with what it is set to now. */
const Rows = ({ settings, status }: { settings: AllSettings; status: Status }) => {
  const { data: spotify } = useResource<Spotify>("/api/spotify");
  const { session } = useGate();
  const { choice } = useTheme();

  return (
    <>
      <RowGroup title="What it shows">
        <OpenRow
          name="Corners and orbits"
          note={describeCorners(settings.planets)}
          picture={<RowSymbol name="planets" />}
          action={() => openSheet("planets")}
        />
        <OpenRow
          name="Forest and clock"
          note={describeForest(settings.forest)}
          picture={<RowSymbol name="forest" />}
          action={() => openSheet("forest")}
        />
        {/* A page can meet the version before, which has none, when the display goes back to it */}
        {settings.garden && (
          <OpenRow
            name="Garden"
            note={describeGarden(settings.garden)}
            picture={<RowSymbol name="garden" />}
            action={() => openSheet("garden")}
          />
        )}
        <OpenRow
          name="Photos"
          note={describePhotos(settings.photos)}
          picture={<RowSymbol name="photos" />}
          action={() => openSheet("photo-settings")}
        />
        <OpenRow
          name="Spotify"
          note={spotify && describeSpotify(spotify, settings.music)}
          picture={<ThemedIcon name="spotify" size={54} />}
          action={() => openSheet("spotify")}
        />
        <OpenRow
          name="Special days"
          note={describeSpecialDays(settings.special_days)}
          picture={<RowSymbol name="special-days" />}
          action={() => openSheet("special-days")}
        />
      </RowGroup>

      <RowGroup title="When and where">
        <OpenRow
          name="Schedule"
          note={describeSchedule(settings.schedule, settings.clock.twenty_four_hour)}
          picture={<RowSymbol name="schedule" />}
          action={() => openSheet("schedule")}
        />
        <OpenRow
          name="Place and units"
          note={describePlaceAndUnits(settings)}
          picture={<RowSymbol name="place" />}
          action={() => openSheet("place")}
        />
      </RowGroup>

      <RowGroup title="This page and the display">
        <OpenRow
          name="Light or dark"
          note={THEME_NOTES[choice]}
          picture={<RowSymbol name="theme" />}
          action={() => openSheet("look")}
        />
        <OpenRow
          name="PIN"
          note={session.pin_set ? "Set" : "Not set, so anyone on your Wi-Fi can use this page"}
          picture={<ThemedIcon name="lock" size={54} />}
          action={() => openSheet("pin")}
        />
        <OpenRow
          name="Software"
          note={describeSoftware(status)}
          picture={<ThemedIcon name="celestial-melody" size={54} />}
          action={() => openSheet("software")}
        />
        <OpenRow
          name="About this display"
          note="Wi-Fi, storage, test patterns and reset"
          picture={<RowSymbol name="device" />}
          action={() => openSheet("device")}
        />
        {session.dev && (
          <OpenRow
            name="Preview"
            note="See the states that are hard to reach"
            picture={<RowSymbol name="preview" />}
            action={() => openSheet("preview")}
          />
        )}
      </RowGroup>
    </>
  );
};

/** A Spotify login comes back to "#/settings/spotify?linked=1": to the sheet it was started from, with its outcome. */
const useSpotifyReturn = ({ detail, query }: PageProps) => {
  const isAnswered = useRef(false);

  useEffect(() => {
    if (detail !== "spotify" || isAnswered.current) return;
    isAnswered.current = true;
    const linked = query.get("linked");
    navigate("settings");
    openSheet("spotify", linked === null ? {} : { linked });
  }, [detail, query]);
};

/** How the display is, and a short list of what can be set. Each row opens one sheet with one job. */
const Settings = (props: PageProps) => {
  const status = useStatus();
  useSpotifyReturn(props);

  return (
    <WhenLoaded
      resource={status}
      failure="The settings couldn't be loaded."
      placeholder={<Placeholder kind="rows" count={9} />}
    >
      {(loaded) => (
        <>
          <Health status={loaded} />
          <WithSettings rows={9}>{(settings) => <Rows settings={settings} status={loaded} />}</WithSettings>
        </>
      )}
    </WhenLoaded>
  );
};

export default Settings;
