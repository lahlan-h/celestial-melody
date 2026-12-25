import { useSyncExternalStore } from "react";

import { uploads } from "./upload/uploads";

export interface NewPhotos {
  /** Chosen on the phone, without an album to go to yet. */
  waiting: readonly File[];
  /** The album that photos were last added to, which the next ones are likely for too. */
  albumId: string | null;
  /** How many of the last ones went on their way, and how many were left out because that album has them. */
  taken: number;
  skipped: number;
  /** The albums that are being asked which of the photos chosen for them they have, once for each choice. */
  checking: readonly string[];
}

// A sheet can only be told words, so the files stand here between being chosen and having an album
let newPhotos: NewPhotos = { waiting: [], albumId: null, taken: 0, skipped: 0, checking: [] };
const listeners = new Set<() => void>();

const setNewPhotos = (change: Partial<NewPhotos>) => {
  newPhotos = { ...newPhotos, ...change };
  listeners.forEach((listener) => listener());
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

/** Keeps photos until their album has been chosen. */
export const keepWaiting = (waiting: readonly File[]) => setNewPhotos({ waiting });

/** Starts photos on their way to an album. The display can take its time to say which of them it has. */
export const addTo = async (albumId: string, files: readonly File[]) => {
  setNewPhotos({ waiting: [], albumId, taken: 0, skipped: 0, checking: [...newPhotos.checking, albumId] });
  const skipped = await uploads.add(albumId, files);
  const answered = newPhotos.checking.indexOf(albumId);
  const checking = newPhotos.checking.filter((_, index) => index !== answered);
  setNewPhotos({ albumId, taken: files.length - skipped, skipped, checking });
};

export const useNewPhotos = () => useSyncExternalStore(subscribe, () => newPhotos);
