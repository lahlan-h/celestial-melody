import { beforeEach, expect, test, vi } from "vitest";

import { ApiError } from "../../../api/client";
import type { Photo } from "../../../api/types";
import { PhotoError } from "./preparePhoto";
import { createUploadQueue, type UploadResult, type UploadSteps } from "./queue";

const file = (name: string) => new File([name], name, { type: "image/jpeg", lastModified: 1 });
const files = (...names: string[]) => names.map(file);
const OUT_OF_REACH = () => new ApiError("No answer.", 0);

beforeEach(() => sessionStorage.clear());

/** A display that keeps albums, a phone that prepares, and a queue between them. */
const setUp = (overrides: Partial<UploadSteps> = {}) => {
  const albums: Record<string, string[]> = { a: ["old"], b: [] };
  const waits: number[] = [];
  const results: UploadResult[] = [];
  const store = async (albumId: string, photo: Blob): Promise<Photo> => {
    const id = await photo.text();
    albums[albumId]!.push(id);
    return { id, added_at: "" };
  };
  const queue = createUploadQueue({
    prepare: async (chosen) => chosen,
    send: store,
    readPhotos: async (albumId) => albums[albumId]!.map((id) => ({ id, added_at: "" })),
    waitToRetry: async (attempts) => void waits.push(attempts),
    onAdded: () => {},
    onFinished: (result) => results.push(result),
    ...overrides,
  });
  const finish = (times = 1) => vi.waitFor(() => expect(results).toHaveLength(times));
  return { queue, albums, waits, results, store, finish };
};

test("photos are sent one at a time, in the order they were chosen", async () => {
  let atOnce = 0;
  let most = 0;
  const { queue, albums, store, results, finish } = setUp({
    send: async (albumId, photo) => {
      most = Math.max(most, ++atOnce);
      await new Promise((resolve) => setTimeout(resolve, 2));
      atOnce--;
      return store(albumId, photo);
    },
  });
  await queue.add("a", files("1", "2"));
  await queue.add("b", files("3"));
  await queue.add("a", files("4"));
  await finish();
  expect(albums).toEqual({ a: ["old", "1", "2", "4"], b: ["3"] });
  expect(most).toBe(1);
  expect(results).toEqual([{ added: 4, failed: 0 }]);
  expect(queue.read()).toEqual([]);
});

test("a photo that cannot be prepared keeps its reason and the others go on", async () => {
  const { queue, albums, results, finish } = setUp({
    prepare: async (chosen) => {
      if (chosen.name === "2") throw new PhotoError("Can't open.");
      return chosen;
    },
  });
  await queue.add("a", files("1", "2", "3"));
  await finish();
  expect(albums.a).toEqual(["old", "1", "3"]);
  expect(results).toEqual([{ added: 2, failed: 1 }]);
  expect(queue.read()).toMatchObject([{ number: 2, state: "failed", reason: "Can't open.", canRetry: false }]);
});

test("a full card stops every photo at the first refusal, and a retry sends them again in order", async () => {
  let isFull = true;
  let sent = 0;
  const { queue, albums, store, finish } = setUp({
    send: async (albumId, photo) => {
      sent++;
      if (isFull) throw new ApiError("Card full.", 507);
      return store(albumId, photo);
    },
  });
  await queue.add("a", files("1", "2"));
  await queue.add("b", files("3"));
  await finish();
  expect(sent).toBe(1);
  expect(queue.read().map(({ state, reason }) => [state, reason])).toEqual(Array(3).fill(["failed", "Card full."]));

  isFull = false;
  queue.retry("a");
  await finish(2);
  expect(albums.a).toEqual(["old", "1", "2"]);
  // The other album's wait for their own retry
  expect(queue.read()).toMatchObject([{ albumId: "b", state: "failed" }]);
});

test("a full album stops its own photos and not another album's", async () => {
  const { queue, albums, store, results, finish } = setUp({
    send: async (albumId, photo) => {
      if (albumId === "a") throw new ApiError("Album full.", 409);
      return store(albumId, photo);
    },
  });
  await queue.add("a", files("1", "2"));
  await queue.add("b", files("3"));
  await finish();
  expect(albums.b).toEqual(["3"]);
  expect(results).toEqual([{ added: 1, failed: 2 }]);
});

test.each([
  ["out of reach", OUT_OF_REACH()],
  ["locked", new ApiError("Locked.", 401, { isLocked: true })],
])("a display that is %s holds the queue up, and the photo goes when it is back", async (_, error) => {
  let refusals = 0;
  const answer = () => {
    if (refusals-- > 0) throw error;
  };
  const states: string[] = [];
  const { queue, albums, waits, store, finish } = setUp({
    readPhotos: async () => {
      answer();
      return [];
    },
    send: async (albumId, photo) => {
      if (waits.length === 0) refusals = 5;
      answer();
      return store(albumId, photo);
    },
  });
  queue.subscribe(() => states.push(queue.read()[0]?.state ?? "gone"));
  await queue.add("a", files("1"));
  await finish();
  expect(albums.a).toEqual(["old", "1"]);
  expect(waits).toEqual([1, 2, 3, 4, 5]);
  expect(states).toContain("held");
  expect(states).not.toContain("failed");
});

test("a display that is busy with other photos holds the queue up for as long as it takes", async () => {
  let refusals = 10;
  const { queue, albums, store, results, finish } = setUp({
    send: async (albumId, photo) => {
      if (refusals-- > 0) throw new ApiError("Busy.", 503);
      return store(albumId, photo);
    },
  });
  await queue.add("a", files("1"));
  await finish();
  expect(albums.a).toEqual(["old", "1"]);
  expect(results).toEqual([{ added: 1, failed: 0 }]);
});

test.each([
  ["silences a display that answers otherwise", OUT_OF_REACH()],
  ["never gets there in time", new ApiError("Too slow.", 408)],
])("a photo that %s is sent three times and no more, and the others go on", async (_, error) => {
  let sent = 0;
  const { queue, albums, store, results, finish } = setUp({
    send: async (albumId, photo) => {
      if ((await photo.text()) !== "1") return store(albumId, photo);
      sent++;
      throw error;
    },
  });
  await queue.add("a", files("1", "2"));
  await finish();
  expect(sent).toBe(3);
  expect(albums.a).toEqual(["old", "2"]);
  expect(results).toEqual([{ added: 1, failed: 1 }]);
  expect(queue.read()).toMatchObject([{ state: "failed", reason: "Sent three times, and never arrived.", canRetry: true }]);
});

test("a photo that arrived although its answer was lost is not sent twice", async () => {
  let isLost = true;
  const { queue, albums, store, results, finish } = setUp({
    send: async (albumId, photo) => {
      const stored = await store(albumId, photo);
      if (!isLost) return stored;
      isLost = false;
      throw OUT_OF_REACH();
    },
  });
  await queue.add("a", files("1", "2"));
  await finish();
  expect(albums.a).toEqual(["old", "1", "2"]);
  expect(results).toEqual([{ added: 2, failed: 0 }]);
});

test("when another phone is adding too, a lost answer means sending again rather than losing the photo", async () => {
  let isLost = true;
  const { queue, albums, store, finish } = setUp({
    send: async (albumId, photo) => {
      if (!isLost) return store(albumId, photo);
      isLost = false;
      albums.a!.push("theirs", "theirs too");
      throw OUT_OF_REACH();
    },
  });
  await queue.add("a", files("1"));
  await finish();
  expect(albums.a).toEqual(["old", "theirs", "theirs too", "1"]);
});

test("cancelling an album stops the photo under way and drops the rest, and leaves other albums alone", async () => {
  const { queue, albums, store, results, finish } = setUp({
    send: (albumId, photo, signal) =>
      albumId === "b"
        ? store(albumId, photo)
        : new Promise((_, reject) => signal.addEventListener("abort", () => reject(signal.reason))),
  });
  await queue.add("a", files("1", "2"));
  await queue.add("b", files("3"));
  await vi.waitFor(() => expect(queue.read()[0]!.state).toBe("sending"));
  queue.cancel("a");
  await finish();
  expect(albums).toEqual({ a: ["old"], b: ["3"] });
  expect(results).toEqual([{ added: 1, failed: 0 }]);
  expect(queue.read()).toEqual([]);
});

test("a queue held up by a silent display can be cancelled", async () => {
  const { queue, results, finish } = setUp({
    send: async () => Promise.reject(OUT_OF_REACH()),
    waitToRetry: (_, signal) => new Promise((resolve) => signal.addEventListener("abort", () => resolve())),
  });
  await queue.add("a", files("1"));
  await vi.waitFor(() => expect(queue.read()[0]!.state).toBe("held"));
  queue.cancel("a");
  await finish();
  expect(results).toEqual([{ added: 0, failed: 0 }]);
});

test("a photo the album has already is left out, until it is removed from the album on any phone", async () => {
  const { queue, albums, finish } = setUp();
  expect(await queue.add("a", files("1", "1"))).toBe(1);
  await finish();
  expect(await queue.add("a", files("1"))).toBe(1);
  expect(await queue.add("b", files("1"))).toBe(0);
  await finish(2);

  albums.a = ["old"];
  expect(await queue.add("a", files("1"))).toBe(0);
  await finish(3);
  expect(albums).toEqual({ a: ["old", "1"], b: ["1"] });
});

test("a photo that was added is still known when the page has been loaded again", async () => {
  const before = setUp();
  await before.queue.add("a", files("1"));
  await before.finish();
  const after = setUp();
  after.albums.a = ["old", "1"];
  expect(await after.queue.add("a", files("1"))).toBe(1);
});

test("while the display does not answer, what was added is taken to be there", async () => {
  let isSilent = false;
  const { queue, finish } = setUp({
    readPhotos: async () => {
      if (isSilent) throw OUT_OF_REACH();
      return [];
    },
  });
  await queue.add("a", files("1"));
  await finish();
  isSilent = true;
  expect(await queue.add("a", files("1"))).toBe(1);
});

test("photos chosen again for an album that is gone fail with the display's word for it", async () => {
  let isGone = false;
  const { queue, results, finish } = setUp({
    readPhotos: async () => {
      if (isGone) throw new ApiError("There is no such album.", 404);
      return [];
    },
  });
  await queue.add("a", files("1"));
  await finish();
  isGone = true;
  expect(await queue.add("a", files("1"))).toBe(0);
  await finish(2);
  expect(results[1]).toEqual({ added: 0, failed: 1 });
  expect(queue.read()).toMatchObject([{ state: "failed", reason: "There is no such album." }]);
});

test("choosing a failed photo again replaces the failure", async () => {
  let isBroken = true;
  const { queue, finish } = setUp({
    prepare: async (chosen) => {
      if (isBroken) throw new PhotoError("Can't open.");
      return chosen;
    },
  });
  await queue.add("a", files("1"));
  await finish();
  isBroken = false;
  expect(await queue.add("a", files("1"))).toBe(0);
  await finish(2);
  expect(queue.read()).toEqual([]);
});

test("the photos that arrived can still be read until the next ones go", async () => {
  const { queue, finish } = setUp();
  await queue.add("a", files("1", "2"));
  await finish();
  expect(queue.readLastAdded().map(({ file: { name }, jpeg }) => [name, jpeg !== null])).toEqual([["1", true], ["2", true]]);
  await queue.add("a", files("3"));
  expect(queue.readLastAdded()).toEqual([]);
  await finish(2);
});
