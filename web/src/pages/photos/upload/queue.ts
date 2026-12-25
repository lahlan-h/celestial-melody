import { ApiError } from "../../../api/client";
import type { Photo } from "../../../api/types";
import { describeFailure } from "./describeFailure";

export interface Upload {
  id: number;
  albumId: string;
  file: File;
  /** Its place among the photos chosen together, from 1. Phones call many of them "image.jpg". */
  number: number;
  /** "held" is one the display did not answer or had no time for, which goes on by itself. */
  state: "waiting" | "preparing" | "sending" | "held" | "added" | "failed";
  /** Why it failed, or empty. */
  reason: string;
  canRetry: boolean;
  /** What is sent, once it is prepared. It is small enough to be shown as well. */
  jpeg: Blob | null;
}

export interface UploadResult {
  added: number;
  failed: number;
}

/** What the queue needs from the phone and the display. */
export interface UploadSteps {
  prepare: (file: File) => Promise<Blob>;
  send: (albumId: string, photo: Blob, signal: AbortSignal) => Promise<Photo>;
  readPhotos: (albumId: string, signal?: AbortSignal) => Promise<Photo[]>;
  /** Resolves when it is worth asking a display again that has not answered `attempts` times. */
  waitToRetry: (attempts: number, signal: AbortSignal) => Promise<void>;
  onAdded: (albumId: string, photo: Photo) => void;
  /** Told when nothing is left to send. */
  onFinished: (result: UploadResult) => void;
}

export const isUnfinished = ({ state }: Upload) => state !== "added" && state !== "failed";

export const countSettled = (uploads: readonly Upload[]) => uploads.filter((upload) => !isUnfinished(upload)).length;

/** A display that answers everything except this photo is not out of reach: something is wrong with the photo. */
const MOST_LOST_SENDS = 3;

const TOO_SLOW = 408;
const BUSY = 503;
const GONE = 404;

/** Whether a photo went out and nobody knows what became of it. */
const isLost = (error: unknown) => error instanceof ApiError && (error.isUnreachable || error.status === TOO_SLOW);

const canGoOnLater = (error: unknown) =>
  isLost(error) || (error instanceof ApiError && (error.isLocked || error.status === BUSY));

const toKey = (albumId: string, { name, size, lastModified }: File) =>
  [albumId, size, lastModified, name].join("/");

const ADDED_FILES = "added-photos";

// A phone short of memory loads the page again behind the owner's back, so they outlast the page
const readAddedFiles = (): Map<string, string> => {
  try {
    return new Map(JSON.parse(sessionStorage.getItem(ADDED_FILES) ?? "[]") as [string, string][]);
  } catch {
    return new Map();
  }
};

const keepAddedFiles = (addedFiles: ReadonlyMap<string, string>) => {
  try {
    sessionStorage.setItem(ADDED_FILES, JSON.stringify([...addedFiles]));
  } catch {
    // Without a store they are known until the page is loaded again
  }
};

/**
 * Sends photos to the display one at a time, in the order they were chosen. It belongs to no page, so that the
 * owner can look around meanwhile. A refused photo is kept with the reason; a display that does not answer or
 * is busy, or a phone that fell asleep, only holds the queue up.
 */
export const createUploadQueue = (steps: UploadSteps) => {
  let uploads: readonly Upload[] = [];
  /** The photos that arrived in the last run, until the next one begins. */
  let lastAdded: readonly Upload[] = [];
  let lastId = 0;
  let isRunning = false;
  let underWay: { albumId: string; controller: AbortController } | null = null;
  let result: UploadResult = { added: 0, failed: 0 };
  /** The photos added from this phone, by the file they came from. */
  const addedFiles = readAddedFiles();
  /** The photos known to be in each album of this run. */
  let knownPhotos = new Map<string, Set<string>>();
  const listeners = new Set<() => void>();

  const setUploads = (next: readonly Upload[]) => {
    uploads = next;
    listeners.forEach((listener) => listener());
  };
  const update = (id: number, change: Partial<Upload>) =>
    setUploads(uploads.map((upload) => (upload.id === id ? { ...upload, ...change } : upload)));

  /**
   * Finds a photo that arrived although its answer was lost. One stranger in the album is taken to be it;
   * with several, another phone is adding too, and a photo twice is better than a photo missing.
   */
  const findArrived = async (albumId: string, signal: AbortSignal): Promise<Photo | null> => {
    const strangers = (await steps.readPhotos(albumId, signal)).filter(
      ({ id }) => !knownPhotos.get(albumId)!.has(id),
    );
    return strangers.length === 1 ? strangers[0]! : null;
  };

  const deliver = async ({ id, albumId }: Upload, jpeg: Blob, signal: AbortSignal): Promise<Photo> => {
    let lostSends = 0;
    for (let attempts = 1; ; attempts++) {
      let isSent = false;
      try {
        if (!knownPhotos.has(albumId)) {
          const photos = await steps.readPhotos(albumId, signal);
          knownPhotos.set(albumId, new Set(photos.map((photo) => photo.id)));
        }
        const arrived = lostSends > 0 ? await findArrived(albumId, signal) : null;
        if (arrived) return arrived;
        // The display has just answered, so it is there
        if (lostSends === MOST_LOST_SENDS) throw new ApiError("Sent three times, and never arrived.", -1);
        update(id, { state: "sending" });
        isSent = true;
        return await steps.send(albumId, jpeg, signal);
      } catch (error) {
        if (signal.aborted || !canGoOnLater(error)) throw error;
        if (isSent && isLost(error)) lostSends++;
        update(id, { state: "held" });
        await steps.waitToRetry(attempts, signal);
        signal.throwIfAborted();
      }
    }
  };

  const fail = (upload: Upload, error: unknown) => {
    const { reason, canRetry, stops } = describeFailure(error);
    const isStopped = (other: Upload) =>
      other.id === upload.id ||
      (other.state === "waiting" && (stops === "everything" || (stops === "album" && other.albumId === upload.albumId)));
    result.failed += uploads.filter(isStopped).length;
    setUploads(uploads.map((other) => (isStopped(other) ? { ...other, state: "failed", reason, canRetry } : other)));
  };

  const process = async (upload: Upload) => {
    const controller = new AbortController();
    underWay = { albumId: upload.albumId, controller };
    try {
      update(upload.id, { state: "preparing" });
      const jpeg = await steps.prepare(upload.file);
      controller.signal.throwIfAborted();
      update(upload.id, { jpeg });
      const photo = await deliver(upload, jpeg, controller.signal);
      knownPhotos.get(upload.albumId)!.add(photo.id);
      addedFiles.set(toKey(upload.albumId, upload.file), photo.id);
      keepAddedFiles(addedFiles);
      result.added++;
      steps.onAdded(upload.albumId, photo);
      update(upload.id, { state: "added" });
    } catch (error) {
      if (!controller.signal.aborted) fail(upload, error);
    } finally {
      underWay = null;
    }
  };

  const run = async () => {
    if (isRunning) return;
    isRunning = true;
    result = { added: 0, failed: 0 };
    lastAdded = [];
    knownPhotos = new Map();
    for (;;) {
      const next = uploads.find(({ state }) => state === "waiting");
      if (!next) break;
      await process(next);
    }
    isRunning = false;
    lastAdded = uploads.filter(({ state }) => state === "added");
    setUploads(uploads.filter(({ state }) => state === "failed"));
    steps.onFinished(result);
  };

  /** Forgets those of the files whose photo has been removed from the album since, on whichever phone. */
  const forgetRemoved = async (albumId: string, files: readonly File[]) => {
    const remembered = files.map((file) => toKey(albumId, file)).filter((key) => addedFiles.has(key));
    if (remembered.length === 0) return;
    try {
      const present = new Set((await steps.readPhotos(albumId)).map(({ id }) => id));
      for (const key of remembered) if (!present.has(addedFiles.get(key)!)) addedFiles.delete(key);
      keepAddedFiles(addedFiles);
    } catch (error) {
      // Without an answer nobody can tell, and what was added last is most likely still there
      if (!(error instanceof ApiError && error.status === GONE)) return;
      // The album went with its photos. Adding them again fails with the display's own word for it
      for (const key of remembered) addedFiles.delete(key);
      keepAddedFiles(addedFiles);
    }
  };

  return {
    read: () => uploads,

    /** The photos that arrived in the last run. While one is under way they are among the others. */
    readLastAdded: () => lastAdded,

    subscribe: (listener: () => void) => {
      listeners.add(listener);
      return () => listeners.delete(listener);
    },

    /** Puts photos at the end of the queue. Resolves to how many were left out because the album has them. */
    add: async (albumId: string, files: readonly File[]): Promise<number> => {
      await forgetRemoved(albumId, files);
      const taken = new Set([
        ...addedFiles.keys(),
        ...uploads.filter(isUnfinished).map((upload) => toKey(upload.albumId, upload.file)),
      ]);
      const isNew = (file: File) => {
        const key = toKey(albumId, file);
        return !taken.has(key) && taken.add(key);
      };
      const wanted = files.filter(isNew);
      const wantedKeys = new Set(wanted.map((file) => toKey(albumId, file)));
      setUploads([
        // One that failed before and is chosen again is a new try, not a second photo
        ...uploads.filter((upload) => upload.state !== "failed" || !wantedKeys.has(toKey(upload.albumId, upload.file))),
        ...wanted.map((file, index): Upload => ({
          id: ++lastId,
          albumId,
          file,
          number: index + 1,
          state: "waiting",
          reason: "",
          canRetry: false,
          jpeg: null,
        })),
      ]);
      if (wanted.length > 0) void run();
      return files.length - wanted.length;
    },

    /** Sends an album's failed photos again, those for which it could help. */
    retry: (albumId: string) => {
      setUploads(
        uploads.map((upload) =>
          upload.albumId === albumId && upload.state === "failed" && upload.canRetry
            ? { ...upload, state: "waiting", reason: "" }
            : upload,
        ),
      );
      void run();
    },

    /** Drops an album's photos that are not on the display yet, failed ones included. */
    cancel: (albumId: string) => {
      setUploads(uploads.filter((upload) => upload.albumId !== albumId || upload.state === "added"));
      if (underWay?.albumId === albumId) underWay.controller.abort();
    },
  };
};
