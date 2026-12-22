import { useEffect, useState } from "react";

import { send, toApiError } from "../../api/client";
import { useSettings } from "../../api/settings";
import type { Spotify } from "../../api/types";
import { useResource } from "../../api/useResource";
import Action from "../../components/Action";
import Button from "../../components/Button";
import ConfirmDialog from "../../components/ConfirmDialog";
import EmptyState from "../../components/EmptyState";
import ErrorText from "../../components/ErrorText";
import Group from "../../components/Group";
import Notice from "../../components/Notice";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import Skeleton from "../../components/Skeleton";
import Toggle from "../../components/Toggle";
import type { PageProps } from "../../Shell";
import Playing from "./Playing";
import SettingsSection, { WithSettings } from "./SettingsSection";

const SPOTIFY_POLL_MS = 5_000;

/** Goes to Spotify to log in. Spotify sends the phone back here through the owner's relay page. */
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
      <Group note="You'll sign in on Spotify's site, then come straight back here.">
        <Row label="Spotify" value="Not linked" />
      </Group>
      {failure && <ErrorText>{failure}</ErrorText>}
      <Button text="Link Spotify" busyText="Opening Spotify…" isBusy={isLeaving} action={() => void link()} />
    </>
  );
};

const LinkedSpotify = ({ spotify, refresh }: { spotify: Spotify; refresh: () => Promise<void> }) => {
  const { change } = useSettings();
  const [isAsking, setIsAsking] = useState(false);

  return (
    <>
      <Group title="Playing now">
        {spotify.playing ? (
          <Playing playing={spotify.playing} />
        ) : (
          <EmptyState title="Nothing is playing" text="Play something on Spotify and it shows up here." />
        )}
      </Group>

      <WithSettings>
        {({ music }) => (
          <Group note="The display goes back to what it was showing a little after the music stops.">
            <Row label="Show music when it starts" detail="Whatever the display is showing">
              <Toggle
                label="Show music when it starts"
                isOn={music.takes_over}
                setIsOn={(takesOver) => void change({ music: { takes_over: takesOver } })}
              />
            </Row>
          </Group>
        )}
      </WithSettings>

      <Group title="Account">
        <Row label="Account" value={spotify.account || "Not known yet"} />
        <Row label="Status" value="✓ Linked" isGood />
        <Action text="Unlink Spotify" isDestructive action={() => setIsAsking(true)} />
      </Group>

      {isAsking && (
        <ConfirmDialog
          title="Unlink Spotify?"
          text="The display stops showing what you're listening to. You can link it again at any time."
          confirmText="Unlink"
          busyText="Unlinking…"
          isDestructive
          onConfirm={async () => {
            await send("POST", "/api/spotify/unlink");
            await refresh();
          }}
          onClose={() => setIsAsking(false)}
        />
      )}
    </>
  );
};

/** Links the display to Spotify, and shows what it hears from there. */
const SpotifySettings = ({ query }: PageProps) => {
  const spotify = useResource<Spotify>("/api/spotify", { pollMs: SPOTIFY_POLL_MS });
  const canLink = spotify.data?.configured === true && !spotify.data.linked;
  // What a login came back with
  const outcome = query.get("linked");

  return (
    <SettingsSection
      title={canLink ? "Link Spotify" : "Spotify"}
      blurb={
        canLink ? "Connect your Spotify account so the display can show what you're listening to." : undefined
      }
      icon={{ name: "spotify", alt: "The Spotify logo" }}
    >
      <ResourceView
        resource={spotify}
        errorTitle="Couldn't load Spotify"
        skeleton={
          <Group>
            <Skeleton rows={3} />
          </Group>
        }
      >
        {(loaded) => (
          <>
            {loaded.linked && outcome === "1" && (
              <Notice tone="info" title="Spotify is linked">
                Play something and the display shows its record.
              </Notice>
            )}
            {loaded.error && (
              <Notice tone="warning" title={loaded.linked ? "Spotify isn't working right now" : "Spotify was unlinked"}>
                {loaded.error}
              </Notice>
            )}
            {!loaded.configured ? (
              <EmptyState
                title="Spotify isn't set up on this display"
                text="Whoever set up the display needs to add its Spotify app details before an account can be linked."
              />
            ) : loaded.linked ? (
              <LinkedSpotify spotify={loaded} refresh={spotify.refresh} />
            ) : (
              <LinkSpotify hasFailed={outcome === "0"} />
            )}
          </>
        )}
      </ResourceView>
    </SettingsSection>
  );
};

export default SpotifySettings;
