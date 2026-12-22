import { act } from "react";
import { beforeEach, expect, test } from "vitest";

import type { AlbumWithPhotos, Status } from "../../api/types";
import { StatusProvider } from "../../api/status";
import { clearResources } from "../../api/useResource";
import { click, fakeDisplay, render, settle } from "../../test/setup";
import Photos from ".";

const ALBUM: AlbumWithPhotos = {
  id: "a1",
  name: "Summer",
  in_rotation: true,
  photo_count: 3,
  cover_photo_id: "p1",
  photos: ["p1", "p2", "p3"].map((id) => ({ id, added_at: "2026-12-22T10:00:00Z" })),
};
const STATUS = { storage: { total_bytes: 0, photo_count: 3, photos_bytes: 0 } } as Status;

const summary = ({ photos, ...album }: AlbumWithPhotos) => album;

/** Shows the album, or all of them, against a display that refuses the methods named. */
const open = async (detail: string | null, refused: string[] = []) => {
  const requests = fakeDisplay(({ method, path }) => {
    if (refused.includes(method)) return { status: 500, body: { error: "Couldn't save." } };
    if (path === "/api/status") return { body: STATUS };
    if (method === "DELETE") return { status: 204 };
    return { body: path === "/api/albums" ? [summary(ALBUM)] : ALBUM };
  });
  await render(
    <StatusProvider>
      <Photos detail={detail} query={new URLSearchParams()} />
    </StatusProvider>,
  );
  await settle();
  return requests;
};

const shownPhotos = () =>
  [...document.querySelectorAll("[data-photo] img")].map((image) => image.getAttribute("src")!.split("/")[3]);

beforeEach(() => {
  clearResources();
  // jsdom has dialogs without the way to open them
  HTMLDialogElement.prototype.showModal = function () {
    this.open = true;
  };
  HTMLDialogElement.prototype.close = function () {
    this.open = false;
  };
});

test("a photo moved without dragging is shown in its new place and the whole order is saved", async () => {
  const requests = await open("a1");
  await click("Photo 1 of 3");
  await click("Later");
  await settle();
  const saved = requests.find(({ method }) => method === "PUT")!;
  expect(saved.path).toBe("/api/albums/a1/order");
  expect(saved.body).toEqual({ photo_ids: ["p2", "p1", "p3"] });
  expect(document.querySelector("dialog h2")!.textContent).toBe("Photo 2 of 3");
});

test("an order the display refuses goes back to what it was", async () => {
  await open("a1", ["PUT"]);
  await click("Photo 1 of 3");
  await click("Later");
  await settle();
  await settle();
  expect(shownPhotos()).toEqual(["p1", "p2", "p3"]);
});

test("a photo is removed only after the question", async () => {
  const requests = await open("a1");
  await click("Photo 2 of 3");
  await click("Remove photo");
  expect(requests.some(({ method }) => method === "DELETE")).toBe(false);
  await click("Remove");
  await settle();
  expect(requests.find(({ method }) => method === "DELETE")!.path).toBe("/api/albums/a1/photos/p2");
  expect(shownPhotos()).toEqual(["p1", "p3"]);
});

test("an album whose deletion is refused stays, with the reason", async () => {
  await open("a1", ["DELETE"]);
  await click("Delete album");
  await click("Delete");
  await settle();
  expect(document.querySelector('[role="alert"]')!.textContent).toBe("Couldn't save.");
  expect(shownPhotos()).toHaveLength(3);
});

test("a switch the display refuses goes back", async () => {
  await open(null, ["PATCH"]);
  const toggle = () => document.querySelector('[role="switch"]')!.getAttribute("aria-checked");
  await act(async () => document.querySelector<HTMLElement>('[role="switch"]')!.click());
  await settle();
  expect(toggle()).toBe("true");
});
