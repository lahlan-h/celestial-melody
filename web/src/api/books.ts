// What the pages know of the owner's books, and what can be done with them. The page of the books and the sheets of
// other pages share it.
import { get, send } from "./client";
import type { Book, Books, FoundBook } from "./types";
import { setResource, useResource } from "./useResource";

const BOOKS_PATH = "/api/books";

const toBookPath = (id: string) => `${BOOKS_PATH}/${encodeURIComponent(id)}`;

export const toYearPath = (year: number | string) => `${BOOKS_PATH}/years/${year}`;

/** What is read, being read and planned, and the target of this year. */
export const useBooks = () => useResource<Books>(BOOKS_PATH);

/** What the form of a book holds. Without a day, a book that is read was finished today. */
export type BookDraft = FoundBook & Pick<Book, "state" | "finished_on">;

// The lists asked for after each change are numbered, so that a slow one does not replace a later one
let lastListAsked = 0;
let lastListShown = 0;

/** Sends a change, and then has every page show the books as they are now. A refusal is thrown. */
const change = async (...request: Parameters<typeof send>) => {
  await send(...request);
  const asked = ++lastListAsked;
  try {
    const books = await get<Books>(BOOKS_PATH);
    if (asked < lastListShown) return;
    lastListShown = asked;
    setResource(BOOKS_PATH, books);
  } catch {
    // The change was taken all the same, and a display that has gone quiet is for the gates to explain
  }
};

const withoutEmptyDay = ({ finished_on, ...rest }: Pick<Book, "state" | "finished_on">) =>
  finished_on === null ? rest : { ...rest, finished_on };

export const addBook = ({ title, author, first_published, state, finished_on }: BookDraft) =>
  change("POST", BOOKS_PATH, { title, author, first_published, ...withoutEmptyDay({ state, finished_on }) });

/**
 * Sends what the form has changed of a book, and nothing that it has left as it was: another phone may have moved
 * the book meanwhile, which a correction of its title is not to take back.
 */
export const changeBook = (id: string, was: BookDraft, now: BookDraft) => {
  const { title, author, first_published, state, finished_on } = now;
  const isCorrected = title !== was.title || author !== was.author || first_published !== was.first_published;
  const isMoved = state !== was.state;
  const hasOtherDay = finished_on !== null && (isMoved || finished_on !== was.finished_on);
  return change("PATCH", toBookPath(id), {
    ...(isCorrected && { details: { title, author, first_published } }),
    ...(isMoved && { state }),
    ...(hasOtherDay && { finished_on }),
  });
};

/** Moves a book to another list. One that is read now was finished today. */
export const moveBook = (id: string, state: Book["state"]) => change("PATCH", toBookPath(id), { state });

export const removeBook = (id: string) => change("DELETE", toBookPath(id));

/** Sets how many books are to be read this year, or null for no target. */
export const setReadingTarget = (target: number | null) => change("PUT", `${BOOKS_PATH}/target`, { target });
