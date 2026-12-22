import { act } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import type { AlbumWithPhotos, Status } from "../../api/types";
import { StatusProvider } from "../../api/status";
import { clearResources } from "../../api/useResource";
import SheetHost from "../../components/SheetHost";
import { useRoute } from "../../router/router";
import { closeSheets } from "../../router/sheets";
import { findSheet } from "../../sheets";
import { click, fakeDisplay, render, settle, submit, type } from "../../test/setup";
import Photos from ".";

const ALBUM: AlbumWithPhotos = {
  id: "a1",
  name: "Summer",
  in_rotation: true,
  photo_count: 3,
  cover_photo_id: "p1",
  photos: ["p1", "p2", "p3"].map((id) => ({ id, added_at: "2026-12-22T10:00:00Z" })),
};
const STATUS = {
  storage: { total_bytes: 0, photo_count: 3, photos_bytes: 0 },
  display: { showing: "planets" },
} as Status;

const summary = ({ photos, ...album }: AlbumWithPhotos) => album;

const Page = () => {
  const { detail, mode, query } = useRoute();
  return <Photos detail={detail} mode={mode} query={query} />;
};

/** Shows the album, or all of them, against a display that refuses the methods named. */
const open = async (address: string, refused: string[] = [], albums = [ALBUM], status = STATUS, isGone = () => false) => {
  window.history.replaceState(null, "", address);
  const added: AlbumWithPhotos["photos"] = [];
  const requests = fakeDisplay(({ method, path }) => {
    if (refused.includes(method)) return { status: 500, body: { error: "Couldn't save." } };
    if (path === "/api/status") return { body: status };
    if (isGone() && path === "/api/albums/a1") return { status: 404, body: { error: "There is no such album." } };
    if (method === "DELETE") return { status: 204 };
    if (method === "POST" && path === "/api/albums") {
      return { status: 201, body: { ...summary(ALBUM), id: "a2", name: "Garden", photo_count: 0, cover_photo_id: null } };
    }
    if (method === "POST") {
      added.push({ id: "p9", added_at: "" });
      return { status: 201, body: added[0] };
    }
    return { body: path === "/api/albums" ? albums.map(summary) : path === "/api/albums/a2" ? { photos: [] } : { ...ALBUM, photos: [...ALBUM.photos, ...added] } };
  });
  await render(
    <StatusProvider>
      <Page />
      <SheetHost findSheet={findSheet} />
    </StatusProvider>,
  );
  await settle();
  return requests;
};

/** Long enough for the browser to have gone back in its history as well. */
const arrive = () => act(async () => void (await new Promise((resolve) => setTimeout(resolve, 30))));

const shownPhotos = () =>
  [...document.querySelectorAll("[data-photo] img")].map((image) => image.getAttribute("src")!.split("/")[3]);
const sentence = () => document.querySelector("h1")!.textContent;
const sheetTitle = () => {
  const sheet = document.querySelector<HTMLElement>("[role=dialog]")!;
  return sheet.dataset.open === "true"
    ? document.getElementById(sheet.getAttribute("aria-labelledby")!)!.textContent
    : null;
};

const choosePhotos = (...names: string[]) =>
  act(async () => {
    const input = document.querySelector<HTMLInputElement>('input[type="file"]')!;
    Object.defineProperty(input, "files", { configurable: true, value: names.map((name) => new File([name], name, { lastModified: 1 })) });
    // jsdom lets no script write what was chosen
    Object.defineProperty(input, "value", { configurable: true, writable: true, value: "" });
    input.dispatchEvent(new Event("change", { bubbles: true }));
  });

/** A phone that can open the photos chosen on it, or cannot. jsdom itself draws nothing. */
const fakePhone = (canOpen: boolean) => {
  const bitmap = { width: 10, height: 10, close: () => {} };
  vi.stubGlobal("createImageBitmap", async () => (canOpen ? bitmap : Promise.reject(new Error())));
  HTMLImageElement.prototype.decode = async () => Promise.reject(new Error());
  HTMLCanvasElement.prototype.toBlob = (done) => done(new Blob(["small"], { type: "image/jpeg" }));
  URL.createObjectURL = () => "blob:photo";
  URL.revokeObjectURL = () => {};
};

/** Keeps the display's answers about an address back until the function returned is called. */
const holdAnswers = (address: string) => {
  const answer = fetch;
  let letGo = () => {};
  const held = new Promise<void>((resolve) => (letGo = resolve));
  vi.stubGlobal("fetch", async (path: string, init: RequestInit) => {
    if (path === address) await held;
    return answer(path, init);
  });
  return () => act(async () => letGo());
};

beforeEach(clearResources);
afterEach(async () => {
  closeSheets();
  await arrive();
});

test("a photo moved without dragging is shown in its new place and the whole order is saved", async () => {
  const requests = await open("#/photos/a1");
  await click("Photo 1 of 3");
  await settle();
  await click("Move later");
  await settle();
  const saved = requests.find(({ method }) => method === "PUT")!;
  expect(saved.path).toBe("/api/albums/a1/order");
  expect(saved.body).toEqual({ photo_ids: ["p2", "p1", "p3"] });
  expect(sheetTitle()).toBe("Photo 2 of 3");
});

test("an order the display refuses goes back to what it was", async () => {
  await open("#/photos/a1", ["PUT"]);
  await click("Photo 1 of 3");
  await settle();
  await click("Move later");
  await settle();
  await settle();
  expect(shownPhotos()).toEqual(["p1", "p2", "p3"]);
});

test("a photo is removed only after the question", async () => {
  const requests = await open("#/photos/a1");
  await click("Photo 2 of 3");
  await settle();
  await click("Remove");
  await settle();
  expect([sheetTitle(), requests.some(({ method }) => method === "DELETE")]).toEqual(["Remove this photo?", false]);
  await act(async () => {
    [...document.querySelectorAll("button")].findLast((button) => button.textContent === "Remove")!.click();
  });
  await arrive();
  expect(requests.find(({ method }) => method === "DELETE")!.path).toBe("/api/albums/a1/photos/p2");
  expect([sheetTitle(), shownPhotos()]).toEqual([null, ["p1", "p3"]]);
});

test("an album whose deletion is refused stays, with the reason", async () => {
  await open("#/photos/a1", ["DELETE"]);
  await click("Edit album");
  await settle();
  await click("Delete album");
  await settle();
  await click("Delete");
  await settle();
  const alerts = [...document.querySelectorAll('[role="alert"]')].map((alert) => alert.textContent);
  expect([sheetTitle(), alerts.includes("Couldn't save.")]).toEqual(["Delete Summer?", true]);
  expect(shownPhotos()).toHaveLength(3);
});

test("a choice the display refuses goes back", async () => {
  await open("#/photos", ["PATCH"]);
  expect(sentence()).toBe("3 photos from Summer are ready for the display.");
  await click("Show Summer on the display");
  await settle();
  const star = document.querySelector('[aria-label="Show Summer on the display"]')!;
  expect(star.getAttribute("aria-pressed")).toBe("true");
});

test("the first photos are given an album before they go", async () => {
  fakePhone(false);
  const requests = await open("#/photos", [], []);
  await choosePhotos("one.jpg", "two.jpg");
  await settle();
  expect([sheetTitle(), requests.some(({ method }) => method === "POST")]).toEqual(["New album", false]);

  await type("Name", "Garden");
  await submit();
  await arrive();
  expect(requests.find(({ method }) => method === "POST")).toMatchObject({ path: "/api/albums", body: { name: "Garden" } });
  expect(sheetTitle()).toBe("No photos added");
  expect(document.querySelector("[role=dialog]")!.textContent).toContain("Your phone can't open this photo.");
  await click("Leave them out");
  await arrive();
  expect(sheetTitle()).toBe(null);
});

test("photos chosen outside an album go only once it is confirmed which", async () => {
  fakePhone(true);
  const requests = await open("#/photos");
  await choosePhotos("one.jpg");
  await settle();
  expect([sheetTitle(), requests.some(({ method }) => method === "POST")]).toEqual(["Choose an album", false]);

  await click("Add 1 photo");
  await arrive();
  expect(requests.find(({ method }) => method === "POST")!.path).toBe("/api/albums/a1/photos");
  expect(sheetTitle()).toBe("Photos added");
  expect(document.querySelector("[role=dialog]")!.textContent).toContain("1 photo added to Summer.");

  await click("Done");
  await arrive();
  await choosePhotos("one.jpg");
  await settle();
  await click("Add 1 photo");
  await settle();
  expect(document.querySelector("[role=dialog]")!.textContent).toContain("Summer has these photos already.");
  expect(document.querySelector("[role=dialog]")!.textContent).not.toContain("1 photo added");
});

test("a card that keeps nothing leads to what mends it, and photos are spoken of only where there are any", async () => {
  const broken = { ...STATUS, storage: { ...STATUS.storage, read_only: true } };
  await open("/#/photos", [], [], broken);
  expect(document.body.textContent).not.toContain("keep playing");
  await click("Mend the memory card");
  await settle();
  expect(sheetTitle()).toBe("The memory card");
});

test("a card that takes no more photos goes on showing the ones it has", async () => {
  await open("/#/photos", [], [ALBUM], { ...STATUS, storage: { ...STATUS.storage, read_only: true } });
  expect(document.body.textContent).toContain("keep playing");
});

test("an album that another phone has deleted is said to be gone once a change to it is refused", async () => {
  let isGone = false;
  await open("#/photos/a1", [], [ALBUM], STATUS, () => isGone);
  isGone = true;
  await click("Show on the display");
  await settle();
  await settle();
  expect(sentence()).toBe("This album is gone.");
});

test("a new name for an album that another phone has deleted leaves a page that says it is gone", async () => {
  let isGone = false;
  await open("#/photos/a1", ["PATCH"], [ALBUM], STATUS, () => isGone);
  await click("Edit album");
  await settle();
  isGone = true;
  await type("Name", "Winter");
  await submit();
  await settle();
  await settle();
  expect(sentence()).toBe("This album is gone.");
});

test("photos chosen again show at once that the display is asked about them, and stay on the page they were chosen on", async () => {
  fakePhone(true);
  await open("#/photos/a1");
  await choosePhotos("again.jpg");
  await arrive();
  await click("Done");
  await arrive();

  const answerNow = holdAnswers("/api/albums/a1");
  await choosePhotos("again.jpg");
  await settle();
  expect(sheetTitle()).toBe("Adding photos");
  const sheet = () => document.querySelector("[role=dialog]")!.textContent;
  expect(sheet()).toContain("Checking which of them Summer has already…");
  await click("Close");
  await arrive();
  await answerNow();
  await arrive();
  expect(sheetTitle()).toBeNull();
});
