import { useEffect, useState } from "react";

import type { Spotify } from "../../api/types";
import styles from "./Playing.module.css";

// The display hears of a track before it has fetched the cover
const COVER_RETRY_MS = 3_000;
const MAX_COVER_TRIES = 5;

/** A track's cover, asked for again while the display does not have it yet. */
const Cover = ({ album }: { album: string }) => {
  const [tries, setTries] = useState(1);
  const [state, setState] = useState<"loading" | "loaded" | "missing">("loading");

  useEffect(() => {
    if (state !== "missing" || tries >= MAX_COVER_TRIES) return;
    const retry = setTimeout(() => {
      setTries(tries + 1);
      setState("loading");
    }, COVER_RETRY_MS);
    return () => clearTimeout(retry);
  }, [state, tries]);

  return (
    <div className={styles.cover}>
      {state !== "missing" && (
        <img
          // The address is the same for every track, so the album in it keeps the browser from showing the last one
          src={`/api/spotify/cover?album=${encodeURIComponent(album)}&try=${tries}`}
          alt=""
          data-state={state}
          onLoad={() => setState("loaded")}
          onError={() => setState("missing")}
        />
      )}
    </div>
  );
};

/** The track Spotify is playing, or has paused. */
const Playing = ({ playing }: { playing: NonNullable<Spotify["playing"]> }) => (
  <div className={styles.playing}>
    <Cover key={`${playing.artist}/${playing.album}`} album={playing.album} />
    <div className={styles.words}>
      <p className={styles.title}>{playing.title}</p>
      <p>{playing.artist}</p>
      <p className={styles.muted}>
        {playing.album}
        {!playing.is_playing && " · Paused"}
      </p>
    </div>
  </div>
);

export default Playing;
