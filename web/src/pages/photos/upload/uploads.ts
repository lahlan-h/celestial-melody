import { useEffect, useEffectEvent, useSyncExternalStore } from "react";

import { get, send } from "../../../api/client";
import type { AlbumWithPhotos, Photo } from "../../../api/types";
import { formatCount } from "../../../display/format";
import { notify } from "../../../messages";
import { preparePhoto } from "./preparePhoto";
import { createUploadQueue, isUnfinished, type UploadResult } from "./queue";

const UPLOAD_LIMIT_MS = 60_000;
const RETRY_WAITS_MS = [2_000, 5_000, 10_000];

/** Waits a little longer each time, but no longer than until the phone wakes up or finds its Wi-Fi. */
const waitToRetry = (attempts: number, signal: AbortSignal) =>
  new Promise<void>((resolve) => {
    const onVisibilityChange = () => {
      if (!document.hidden) goOn();
    };
    const goOn = () => {
      clearTimeout(timer);
      document.removeEventListener("visibilitychange", onVisibilityChange);
      window.removeEventListener("online", goOn);
      signal.removeEventListener("abort", goOn);
      resolve();
    };
    const timer = setTimeout(goOn, RETRY_WAITS_MS[attempts - 1] ?? RETRY_WAITS_MS.at(-1));
    document.addEventListener("visibilitychange", onVisibilityChange);
    window.addEventListener("online", goOn);
    signal.addEventListener("abort", goOn);
  });

const addedListeners = new Set<(albumId: string, photo: Photo) => void>();
const finishedListeners = new Set<() => void>();

const announce = ({ added, failed }: UploadResult) => {
  if (failed > 0 && added > 0) notify(`${formatCount(added, "photo")} added, ${failed} couldn't be`);
  else if (failed > 0) notify(`${formatCount(failed, "photo")} couldn't be added`);
  else if (added > 0) notify(`${formatCount(added, "photo")} added`);
  finishedListeners.forEach((listener) => listener());
};

/** The photos on their way from this phone to the display. */
export const uploads = createUploadQueue({
  prepare: preparePhoto,
  send: (albumId, photo, signal) =>
    send<Photo>("POST", `/api/albums/${albumId}/photos`, photo, { signal, quiet: true, limitMs: UPLOAD_LIMIT_MS }),
  readPhotos: async (albumId, signal) => (await get<AlbumWithPhotos>(`/api/albums/${albumId}`, { signal })).photos,
  waitToRetry,
  onAdded: (albumId, photo) => addedListeners.forEach((listener) => listener(albumId, photo)),
  onFinished: announce,
});

// Closing the page is the one way to lose photos that are still on their way, so the browser asks first
const askBeforeLeaving = (event: BeforeUnloadEvent) => event.preventDefault();
uploads.subscribe(() => {
  if (uploads.read().some(isUnfinished)) window.addEventListener("beforeunload", askBeforeLeaving);
  else window.removeEventListener("beforeunload", askBeforeLeaving);
});

export const useUploads = () => useSyncExternalStore(uploads.subscribe, uploads.read);

/** The photos that arrived the last time, for a sheet that is still open. */
export const useLastAdded = () => useSyncExternalStore(uploads.subscribe, uploads.readLastAdded);

/** Tells a page of each photo that has arrived, and when the last one has. */
export const useUploadEvents = ({
  onAdded,
  onFinished,
}: {
  onAdded?: (albumId: string, photo: Photo) => void;
  onFinished: () => void;
}) => {
  const added = useEffectEvent((albumId: string, photo: Photo) => onAdded?.(albumId, photo));
  const finished = useEffectEvent(() => onFinished());

  useEffect(() => {
    const addedListener = (albumId: string, photo: Photo) => added(albumId, photo);
    const finishedListener = () => finished();
    addedListeners.add(addedListener);
    finishedListeners.add(finishedListener);
    return () => {
      addedListeners.delete(addedListener);
      finishedListeners.delete(finishedListener);
    };
  }, []);
};
