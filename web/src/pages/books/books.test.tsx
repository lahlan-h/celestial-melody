import { act } from "react";
import { afterEach, beforeEach, expect, test } from "vitest";

import { StatusProvider } from "../../api/status";
import type { Book, Books } from "../../api/types";
import { clearResources } from "../../api/useResource";
import Messages from "../../components/Messages";
import SheetHost from "../../components/SheetHost";
import { closeSheets } from "../../router/sheets";
import { findSheet } from "../../sheets";
import { click, fakeDisplay, render, settle, submit, type, type FakeRequest } from "../../test/setup";
import BooksPage from ".";

const makeBook = (id: string, changes: Partial<Book>): Book => ({
  id, title: "Emma", author: "Jane Austen", first_published: 1815, state: "read", finished_on: null,
  added_at: "2026-12-01T10:00:00Z", ...changes,
});
const READ = makeBook("b1", { finished_on: "2026-03-03" });
const READING = makeBook("b2", { title: "Dracula", author: "Bram Stoker", first_published: null, state: "reading" });
const PLANNED = makeBook("b3", { title: "Walden", author: "", state: "planned" });
const BOOKS: Books = {
  year: 2026, target: 24, read: [READ], reading: [READING], planned: [PLANNED], years: [{ year: 2025, target: 20, read: 18 }],
};
const NOTHING: Books = { year: 2026, target: null, read: [], reading: [], planned: [], years: [] };
const UNREACHABLE = "Couldn't reach the book search.";

interface Fake {
  books?: Books;
  isSynced?: boolean;
  refusal?: string;
  answerSearch?: () => ReturnType<Parameters<typeof fakeDisplay>[0]>;
}

/** Shows the page, and returns what the display is told and what the search is asked. */
const open = async ({ books = BOOKS, isSynced = true, refusal, answerSearch = () => ({ body: [] }) }: Fake = {}) => {
  const requests = fakeDisplay(({ method, path }) => {
    if (path === "/api/status") {
      return { body: { time: { now: "2026-12-22T09:41:00+11:00", synced: isSynced }, display: { showing: "planets" } } };
    }
    if (path.startsWith("/api/books/search")) return answerSearch();
    if (path === "/api/books/years/2025") return { body: { year: 2025, target: 20, books: [makeBook("b9", { title: "Cranford", finished_on: "2025-08-02" })] } };
    if (method === "GET") return { body: books };
    if (refusal) return { status: 400, body: { error: refusal } };
    return method === "DELETE" ? { status: 204 } : { body: {} };
  });
  await render(
    <StatusProvider>
      <BooksPage />
      <SheetHost findSheet={findSheet} />
      <Messages />
    </StatusProvider>,
  );
  await settle();
  return {
    told: () => requests.filter(({ method }) => method !== "GET").map(({ method, path, body }: FakeRequest) => [method, path, body]),
    searches: () => requests.filter(({ path }) => path.startsWith("/api/books/search")).map(({ path }) => path),
  };
};

/** Long enough for the browser to have gone back in its history as well, and for a search to begin. */
const arrive = (ms = 30) => act(async () => void (await new Promise((resolve) => setTimeout(resolve, ms))));
const SEARCH_BEGINS_MS = 550;
const SHEET_IS_GONE_MS = 400;

const readPage = () => document.body.textContent!;
const isSheetOpen = () => document.querySelector<HTMLElement>("[role=dialog]")?.dataset.open === "true";
const findBox = (label: string) =>
  [...document.querySelectorAll("input")].find((input) => input.labels?.[0]?.firstChild?.textContent === label);
const choose = (label: string, value: string) =>
  act(async () => {
    const select = [...document.querySelectorAll("select")].find((each) => each.labels![0]!.textContent!.startsWith(label))!;
    select.value = value;
    select.dispatchEvent(new Event("change", { bubbles: true }));
  });

beforeEach(() => clearResources());

afterEach(async () => {
  closeSheets();
  await arrive();
});

test("the page says how the year goes, and has the three lists and the years before", async () => {
  await open();
  expect(document.querySelector("h1")!.textContent).toBe("1 book read in 2026, towards your target of 24.");
  const groups = [...document.querySelectorAll("section:not([role=dialog])")].map((section) => section.textContent);
  expect(groups).toEqual([
    "Reading nowDraculaBram StokerFinished",
    "Planning to readWaldenStart",
    "Read in 2026EmmaJane Austen, finished 3 March",
    "Other years202518 books read, target of 20",
  ]);
  expect(document.querySelector("img")!.getAttribute("src")).toBe("/api/art/gardens/2026?version=1-1-24");
});

test("with nothing in it the page says what a book does, and offers the first one and a target", async () => {
  await open({ books: NOTHING });
  expect(document.querySelector("h1")!.textContent).toBe("No books read in 2026 yet.");
  expect(readPage()).toContain("opens a flower in the garden");
  expect(document.querySelector("section:not([role=dialog])")).toBeNull();
  await click("Set a target");
  await arrive();
  expect(isSheetOpen()).toBe(true);
});

test("a display that knows no year yet still takes books", async () => {
  await open({ books: { ...NOTHING, year: null }, isSynced: false });
  expect(document.querySelector("h1")!.textContent).toBe("No books yet.");
  expect(document.querySelector("img")).toBeNull();
  expect(readPage()).toContain("Add a book");
});

test("a book is finished or started with one tap, which can be taken back", async () => {
  const { told } = await open();
  await click("Finished: Dracula");
  await settle();
  await click("Undo");
  await settle();
  await click("Start: Walden");
  await settle();
  expect(told()).toEqual([
    ["PATCH", "/api/books/b2", { state: "read" }],
    ["PATCH", "/api/books/b2", { state: "reading" }],
    ["PATCH", "/api/books/b3", { state: "reading" }],
  ]);
});

test("a book that is found fills the form, and is added as it stands there", async () => {
  const { told, searches } = await open({
    answerSearch: () => ({ body: [{ title: "Persuasion", author: "Jane Austen", first_published: 1817 }] }),
  });
  await click("Add a book");
  await arrive();
  await type("Title or author", "persuasion & co");
  await arrive(SEARCH_BEGINS_MS);
  expect(searches()).toEqual(["/api/books/search?q=persuasion%20%26%20co"]);
  await click("PersuasionJane Austen, 1817");
  await arrive();
  expect(["Title", "Author", "Year it came out", "Finished on"].map((label) => findBox(label)!.value)).toEqual([
    "Persuasion", "Jane Austen", "1817", "2026-12-22",
  ]);
  await choose("List", "planned");
  expect(findBox("Finished on")).toBeUndefined();
  await click("Add");
  await arrive();
  expect(told()).toEqual([
    ["POST", "/api/books", { title: "Persuasion", author: "Jane Austen", first_published: 1817, state: "planned" }],
  ]);
  expect(isSheetOpen()).toBe(false);
});

test("nothing is searched for while a title is too short to find", async () => {
  const { searches } = await open();
  await click("Add a book");
  await arrive();
  await type("Title or author", " It ");
  await arrive(SEARCH_BEGINS_MS);
  expect(searches()).toEqual([]);
});

test("without the search the page says so, and the book can be typed in with what was typed already", async () => {
  const { told } = await open({ answerSearch: () => ({ status: 502, body: { error: UNREACHABLE } }) });
  await click("Add a book");
  await arrive();
  await type("Title or author", "Emma");
  await arrive(SEARCH_BEGINS_MS);
  expect(readPage()).toContain(`You can still type the book in yourself. ${UNREACHABLE}`);
  await click("Type it in yourself");
  await arrive();
  expect(findBox("Title")!.value).toBe("Emma");
  await type("Year it came out", "18x15");
  await type("Finished on", "2026-03-03");
  await click("Add");
  await arrive();
  expect(told()).toEqual([
    ["POST", "/api/books", { title: "Emma", author: "", first_published: 1815, state: "read", finished_on: "2026-03-03" }],
  ]);
});

test("a display that does not know the day takes none after the phone's own", async () => {
  const { told } = await open({ isSynced: false, answerSearch: () => ({ status: 502, body: { error: UNREACHABLE } }) });
  await click("Add a book");
  await arrive();
  await type("Title or author", "Emma");
  await arrive(SEARCH_BEGINS_MS);
  await click("Type it in yourself");
  await arrive();
  await type("Finished on", "2199-01-01");
  await click("Add");
  await arrive();
  expect(told()).toEqual([]);
  expect(document.querySelector("[role=dialog] [role=alert]")!.textContent).toContain("can't be in the future");
});

test("a book without a title cannot be sent, and a refusal stays beside the form with what was typed", async () => {
  const { told } = await open({ refusal: "The day you finished a book can't be in the future." });
  await click("EmmaJane Austen, finished 3 March");
  await arrive();
  await type("Title", "  ");
  await submit();
  expect(told()).toEqual([]);
  await type("Title", "Emma, again");
  await submit();
  await settle();
  expect(document.querySelector("[role=dialog] [role=alert]")!.textContent).toContain("can't be in the future");
  expect(findBox("Title")!.value).toBe("Emma, again");
});

test("a book's details, its list and its day can be put right, and only what was changed is sent", async () => {
  const { told } = await open();
  await click("EmmaJane Austen, finished 3 March");
  await arrive();
  await type("Author", "");
  await type("Finished on", "2026-02-01");
  await click("Save");
  await arrive(SHEET_IS_GONE_MS);
  await click("EmmaJane Austen, finished 3 March");
  await arrive();
  await choose("List", "reading");
  await click("Save");
  await arrive();
  const details = { title: "Emma", author: "Jane Austen", first_published: 1815 };
  expect(told()).toEqual([
    ["PATCH", "/api/books/b1", { details: { ...details, author: "" }, finished_on: "2026-02-01" }],
    ["PATCH", "/api/books/b1", { state: "reading" }],
  ]);
});

test("a book that is opened while the one before slides away has its own title in the form", async () => {
  await open();
  await click("EmmaJane Austen, finished 3 March");
  await arrive();
  await type("Title", "Emma, again");
  await click("Cancel");
  await arrive();
  await click("DraculaBram Stoker");
  await arrive();
  expect(findBox("Title")!.value).toBe("Dracula");
});

test("a book that is removed can be had back", async () => {
  const { told } = await open();
  await click("EmmaJane Austen, finished 3 March");
  await arrive();
  await click("Remove");
  await arrive();
  await click("Undo");
  await settle();
  const { id: _, added_at: __, ...kept } = READ;
  expect(told()).toEqual([
    ["DELETE", "/api/books/b1", {}],
    ["POST", "/api/books", kept],
  ]);
});

test("the target of the year before is suggested, and a target can be taken away", async () => {
  const { told } = await open({ books: { ...BOOKS, target: null } });
  await click("Set a target");
  await arrive();
  expect(findBox("Books to read this year")!.value).toBe("20");
  expect(readPage()).not.toContain("No target");
  await type("Books to read this year", "30");
  await submit();
  await arrive();
  expect(told()).toEqual([["PUT", "/api/books/target", { target: 30 }]]);
});

test("a target can be taken away", async () => {
  const { told } = await open();
  await click("target of 24.");
  await arrive();
  await click("No target");
  await arrive();
  expect(told()).toEqual([["PUT", "/api/books/target", { target: null }]]);
});

test("a year that is over shows its garden and its books", async () => {
  await open();
  await click("202518 books read, target of 20");
  await arrive();
  const sheet = document.querySelector("[role=dialog]")!;
  expect(sheet.textContent).toContain("The garden of 2025");
  expect(sheet.textContent).toContain("CranfordJane Austen, finished 2 August");
  expect(sheet.querySelector("img")!.getAttribute("src")).toBe("/api/art/gardens/2025?version=1-20");
});
