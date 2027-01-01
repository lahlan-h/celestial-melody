import { act } from "react";
import { afterEach, beforeEach, expect, test } from "vitest";

import { moveBook, setReadingTarget, useBooks } from "../../api/books";
import { StatusProvider } from "../../api/status";
import type { Book, Books, Settings } from "../../api/types";
import { clearResources } from "../../api/useResource";
import Messages from "../../components/Messages";
import SheetHost from "../../components/SheetHost";
import { closeSheets, openSheet } from "../../router/sheets";
import { findSheet } from "../../sheets";
import { click, fakeDisplay, render, settle, type } from "../../test/setup";
import BooksPage from ".";

const EMMA: Book = {
  id: "b1", title: "Emma", author: "Jane Austen", first_published: 1815, state: "read", finished_on: "2027-01-01",
  added_at: "2026-12-01T10:00:00Z",
};
const DRACULA: Book = { ...EMMA, id: "b2", title: "Dracula", author: "", state: "reading", finished_on: null };
const BOOKS: Books = { year: 2027, target: null, read: [EMMA], reading: [DRACULA], planned: [], years: [] };
const SETTINGS = {
  planets: {
    view: "planets", orbits: true, trails: false, corners: ["date", "none", "weather", "none"],
    book_corners: ["none", "none", "none", "none"], christmas_countdown: "none",
  },
  weather: { place: { name: "Hobart" }, units: "celsius" },
} as unknown as Settings;

/** Shows the page on 2 January, and returns what the display is told. */
const open = async () => {
  let books = BOOKS;
  const requests = fakeDisplay(({ path, body }) => {
    if (path === "/api/status") {
      return { body: { time: { now: "2027-01-02T09:41:00+11:00", synced: true }, display: { showing: "planets" } } };
    }
    if (path === "/api/settings") return { body: SETTINGS };
    if (path === "/api/books/target") books = { ...books, ...(body as { target: number }) };
    return { body: books };
  });
  await render(
    <StatusProvider>
      <BooksPage />
      <SheetHost findSheet={findSheet} />
      <Messages />
    </StatusProvider>,
  );
  await settle();
  return () => requests.filter(({ method }) => method !== "GET").map(({ body }) => body as Record<string, unknown>);
};

const arrive = (ms = 30) => act(async () => void (await new Promise((resolve) => setTimeout(resolve, ms))));
const isSheetOpen = () => document.querySelector<HTMLElement>("[role=dialog]")?.dataset.open === "true";

beforeEach(() => clearResources());

afterEach(async () => {
  closeSheets();
  await arrive();
});

// A box for a date is empty as well while one part of the date is missing
test("a day that is empty is asked for, rather than the old one kept without a word", async () => {
  await open();
  await click("EmmaJane Austen, finished 1 January");
  await arrive();
  await type("Finished on", "");
  await click("Save");
  await arrive();
  expect(isSheetOpen()).toBe(true);
});

test("a new book with an empty day is not put down as finished today", async () => {
  const told = await open();
  await act(async () => openSheet("book", { title: "Walden" }));
  await arrive();
  await type("Finished on", "");
  await click("Add");
  await arrive();
  expect(told()).toEqual([]);
});

test("an author that is put right does not take back what another phone has done with the book", async () => {
  const told = await open();
  await click("Dracula");
  await arrive();
  // Another phone says "Finished" now, which this one does not know
  await type("Author", "Bram Stoker");
  await click("Save");
  await arrive();
  expect(told()).toHaveLength(1);
  expect(told()[0]).not.toHaveProperty("state");
});

test("the pictures of the widgets follow a target that is set from their sheet", async () => {
  await open();
  await act(async () => openSheet("planets"));
  await arrive();
  const findPicture = () =>
    [...document.querySelectorAll("img")].map((each) => each.getAttribute("src")!).find((src) => src.includes("books-target"));
  const before = findPicture();
  expect(before).toBeDefined();
  await act(async () => setReadingTarget(24));
  await arrive();
  expect(findPicture()).not.toBe(before);
});

test("of two changes at once the list shows both, whichever answer comes last", async () => {
  let taken = 0;
  fakeDisplay(({ method }) => {
    if (method === "PATCH") taken++;
    return { body: { ...BOOKS, target: taken } };
  });
  const answer = globalThis.fetch;
  let lists = 0;
  globalThis.fetch = (async (path: string, init: RequestInit) => {
    const answered = await answer(path, init);
    // The first list after a change is slow
    if ((init.method ?? "GET") === "GET" && ++lists === 2) await new Promise((resolve) => setTimeout(resolve, 60));
    return answered;
  }) as typeof fetch;
  let seen: Books | undefined;
  const Page = () => {
    seen = useBooks().data;
    return null;
  };
  await render(<Page />);
  await settle();
  await act(async () => {
    const first = moveBook("b1", "reading");
    await new Promise((resolve) => setTimeout(resolve, 20));
    await Promise.all([first, moveBook("b2", "read")]);
  });
  expect(seen!.target).toBe(2);
});
