import { useEffect, useState } from "react";

import { send, toApiError } from "../../../api/client";
import { useSettings } from "../../../api/settings";
import type { Spotify } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import Actions from "../../../components/Actions";
import Note from "../../../components/Note";
import Placeholder from "../../../components/Placeholder";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import TextButton from "../../../components/TextButton";
import ThemedIcon from "../../../components/ThemedIcon";
import WhenLoaded from "../../../components/WhenLoaded";
import { openSheet } from "../../../router/sheets";
import type { SheetProps } from "../../../sheets";
import styles from "../settings.module.css";
import WithSettings from "../WithSettings";

const SPOTIFY_POLL_MS = 5_000;

/** Goes to Spotify to log in. Spotify sends the phone back to this sheet through the owner's relay page. */
const LinkSpotify = ({ hasFailed }: { hasFailed: boolean }) => {
  const [isLeaving, setIsLeaving] = useState(false);
  const [failure, setFailure] = useState(hasFailed ? "Spotify wasn't linked. Try again." : "");

  // The browser's back button can bring this page back exactly as it was left
  useEffect(() => {
    const comeBack = () => setIsLeaving(false);
    window.addEventListener("pageshow", comeBack);
    return () => window.removeEventListener("pageshow", comeBack);
  }, []);

  const link = async () => {
    setIsLeaving(true);
    setFailure("");
    try {
      const { url } = await send<{ url: string }>("POST", "/api/spotify/login", {}, { quiet: true });
      window.location.assign(url);
    } catch (error) {
      setFailure(toApiError(error).message);
      setIsLeaving(false);
    }
  };

  return (
    <>
      <Note>Link your account, and the display turns the album cover like a record while you listen.</Note>
      <Note>You sign in on Spotify's own site, then come straight back here.</Note>
      <Problem text={failure} />
      <Actions>
        <PrimaryButton
          text="Link Spotify"
          busyText="Opening Spotify…"
          isBusy={isLeaving}
          action={() => void link()}
        />
      </Actions>
    </>
  );
};

const describePlaying = (playing: Spotify["playing"]): string => {
  if (playing === null) return "Nothing is playing right now.";
  // A podcast has no artist
  const by = playing.artist === "" ? "" : ` by ${playing.artist}`;
  return `${playing.is_playing ? "Playing" : "Paused on"} ${playing.title}${by}.`;
};

const LinkedSpotify = ({ spotify, isNew }: { spotify: Spotify; isNew: boolean }) => {
  const { change } = useSettings();

  return (
    <>
      <p className={styles.statement} aria-live="polite">
        {spotify.account ? `Linked to ${spotify.account}.` : "Linked."} {!spotify.error && describePlaying(spotify.playing)}
      </p>
      {(spotify.error || (isNew && !spotify.playing)) && (
        <div className={styles.words}>
          <Note isWarning={spotify.error !== ""}>
            {spotify.error || "Play something, and the display shows its record."}
          </Note>
        </div>
      )}
      <WithSettings rows={1}>
        {({ music }) => (
          <SwitchRow
            name="Switch to music when it plays"
            note="And back when it stops"
            isOn={music.takes_over}
            setIsOn={(takesOver) => void change({ music: { takes_over: takesOver } })}
          />
        )}
      </WithSettings>
      <TextButton text="Unlink Spotify" isDanger action={() => openSheet("unlink-spotify")} />
    </>
  );
};

/** Links the display to Spotify, and says what it hears from there. */
const SpotifySheet = ({ details }: SheetProps) => {
  const spotify = useResource<Spotify>("/api/spotify", { pollMs: SPOTIFY_POLL_MS });

  return (
    <Sheet title="Spotify">
      <div className={styles.icon}>
        <ThemedIcon name="spotify" size={64} />
      </div>
      <WhenLoaded
        resource={spotify}
        failure="Spotify couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={2} />}
        isPart
      >
        {(loaded) => {
          if (!loaded.configured) {
            return (
              <>
                <p className={styles.statement}>Spotify isn't set up on this display.</p>
                <Note>Whoever made the display has to add its Spotify app details before an account can be linked.</Note>
              </>
            );
          }
          if (loaded.linked) return <LinkedSpotify spotify={loaded} isNew={details.linked === "1"} />;
          return (
            <>
              {loaded.error && <Note isWarning>{loaded.error}</Note>}
              <LinkSpotify hasFailed={details.linked === "0"} />
            </>
          );
        }}
      </WhenLoaded>
    </Sheet>
  );
};

export default SpotifySheet;
