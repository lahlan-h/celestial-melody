import type { Book, Books, BookState, FoundBook, YearOfBooks } from "../../api/types.ts";
import { json, Refusal, type Route } from "../../../mock/http.ts";
import type { Scenario } from "../../../mock/scenarios.ts";
import { displayTime } from "../../../mock/schedule.ts";
import type { World } from "../../../mock/world.ts";

const LONGEST_TITLE = 200;
const LONGEST_AUTHOR = 120;
const LARGEST_TARGET = 500;
const DAY = /^\d{4}-\d\d-\d\d$/;

export interface BooksWorld {
  books: Book[];
  /** By the year. */
  targets: Record<number, number>;
}

let lastId = 0;
const makeId = () => (++lastId).toString(16).padStart(16, "0");

/** Classics that belong to everybody, which the search finds as well. */
const CLASSICS: readonly (readonly [title: string, author: string, published: number])[] = [
  ["Pride and Prejudice", "Jane Austen", 1813],
  ["Frankenstein", "Mary Shelley", 1818],
  ["Persuasion", "Jane Austen", 1817],
  ["My Brilliant Career", "Miles Franklin", 1901],
  ["The War of the Worlds", "H. G. Wells", 1898],
  ["Great Expectations", "Charles Dickens", 1861],
  ["Wuthering Heights", "Emily Brontë", 1847],
  ["Jane Eyre", "Charlotte Brontë", 1847],
  ["The Time Machine", "H. G. Wells", 1895],
  ["Middlemarch", "George Eliot", 1871],
  ["The Moonstone", "Wilkie Collins", 1868],
  ["Dracula", "Bram Stoker", 1897],
  ["Cranford", "Elizabeth Gaskell", 1853],
];

const toFound = ([title, author, published]: (typeof CLASSICS)[number]): FoundBook => ({
  title, author, first_published: published,
});

const makeBook = (index: number, state: BookState, finishedOn: string | null): Book => ({
  id: makeId(),
  ...toFound(CLASSICS[index]!),
  state,
  finished_on: finishedOn,
  added_at: new Date().toISOString(),
});

export const createBooks = (scenario: Scenario): BooksWorld => {
  if (scenario.isFresh || scenario.isEmpty) return { books: [], targets: {} };
  const year = new Date().getFullYear();
  return {
    books: [
      ...[0, 1, 2, 3, 4, 5, 6].map((index) => makeBook(index, "read", `${year}-01-01`)),
      makeBook(7, "reading", null),
      makeBook(8, "reading", null),
      makeBook(9, "planned", null),
      makeBook(10, "planned", null),
      makeBook(11, "read", `${year - 1}-11-20`),
      makeBook(12, "read", `${year - 1}-08-02`),
    ],
    targets: { [year]: 12, [year - 1]: 10 },
  };
};

const readToday = (world: World) => (world.settings.dev.clock_synced ? displayTime(world).slice(0, 10) : null);

const readInYear = ({ books: { books } }: World, year: number) =>
  books
    .filter(({ finished_on: day }) => day !== null && Number(day.slice(0, 4)) === year)
    .sort((one, other) => other.finished_on!.localeCompare(one.finished_on!));

const listYears = (world: World) => {
  const { books, targets } = world.books;
  const finished = books.flatMap(({ finished_on: day }) => (day === null ? [] : [Number(day.slice(0, 4))]));
  const years = new Set([...finished, ...Object.keys(targets).map(Number)]);
  return [...years]
    .sort((one, other) => other - one)
    .map((year) => ({ year, target: targets[year] ?? null, read: readInYear(world, year).length }));
};

const findYear = (world: World): number | null => {
  const today = readToday(world);
  return today === null ? (listYears(world)[0]?.year ?? null) : Number(today.slice(0, 4));
};

/** What the garden of a year grows from: of this year if none is named. */
export const countBooks = (world: World, year = findYear(world)) => ({
  read: year === null ? 0 : readInYear(world, year).length,
});

const readBooks = (world: World): Books => {
  const year = findYear(world);
  const inState = (state: BookState) => world.books.books.filter((book) => book.state === state);
  return {
    year,
    target: year === null ? null : (world.books.targets[year] ?? null),
    read: year === null ? [] : readInYear(world, year),
    reading: inState("reading"),
    planned: inState("planned"),
    years: listYears(world).filter((each) => each.year !== year),
  };
};

/** The book as the display keeps it, or the refusal it gives. */
const settle = (world: World, book: Book): Book => {
  const today = readToday(world);
  const title = book.title.trim();
  if (title === "" || title.length > LONGEST_TITLE) throw new Refusal(400, "A book's title needs 1 to 200 characters.");
  if (book.author.length > LONGEST_AUTHOR) throw new Refusal(400, "An author's name can have at most 120 characters.");
  if (book.first_published !== null && !Number.isInteger(book.first_published)) {
    throw new Refusal(400, "The year a book came out must be a year, such as 1813.");
  }
  if (!["read", "reading", "planned"].includes(book.state)) throw new Refusal(400, "A book is read, being read or planned.");
  if (book.state !== "read") {
    if (book.finished_on === null) return { ...book, title };
    throw new Refusal(400, "Only a book that you have read has a day you finished it.");
  }
  const day = book.finished_on ?? today;
  if (day === null) throw new Refusal(409, "The display's clock isn't set yet. Choose the day you finished this book.");
  if (!DAY.test(day)) throw new Refusal(400, "The day you finished a book must be a date such as 2001-02-28.");
  if (today !== null && day > today) throw new Refusal(400, "The day you finished a book can't be in the future.");
  return { ...book, title, finished_on: day };
};

const findIndex = (world: World, id: string | undefined): number => {
  const index = world.books.books.findIndex((book) => book.id === id);
  if (index === -1) throw new Refusal(404, "This book is no longer on the display.");
  return index;
};

/** Makes a route that changes something, which a card that cannot be written to refuses. */
const change = (method: string, path: string, answer: Parameters<typeof json>[2], status?: number): Route =>
  json(method, path, (request) => {
    if (request.world.scenario.isReadOnly) throw new Refusal(507, "The display couldn't save this to its storage.");
    return answer(request);
  }, status);

export const booksRoutes: Route[] = [
  json("GET", "/api/books", ({ world }) => readBooks(world)),
  json("GET", "/api/books/search", ({ world, query }): FoundBook[] => {
    if (world.settings.dev.offline) throw new Refusal(502, "Couldn't reach the book search.");
    const wanted = (query.get("q") ?? "").trim().toLowerCase();
    if (wanted.length < 3) return [];
    return CLASSICS.filter((book) => book.join(" ").toLowerCase().includes(wanted)).map(toFound);
  }),
  json("GET", "/api/books/years/:year", ({ world, params }): YearOfBooks => {
    const year = Number(params.year);
    return { year, target: world.books.targets[year] ?? null, books: readInYear(world, year) };
  }),
  change("POST", "/api/books", ({ world, body }) => {
    const added = { author: "", first_published: null, finished_on: null, ...body } as unknown as Book;
    const book = settle(world, { ...added, id: makeId(), added_at: new Date().toISOString() });
    world.books.books.unshift(book);
    return book;
  }, 201),
  change("PUT", "/api/books/target", ({ world, body: { target } }) => {
    const today = readToday(world);
    if (today === null) {
      throw new Refusal(409, "The display's clock isn't set yet, so it doesn't know which year this is.");
    }
    const year = Number(today.slice(0, 4));
    if (target === null) {
      delete world.books.targets[year];
      return {};
    }
    if (!Number.isInteger(target) || Number(target) < 1 || Number(target) > LARGEST_TARGET) {
      throw new Refusal(400, "A target must be a whole number from 1 to 500.");
    }
    world.books.targets[year] = Number(target);
    return {};
  }),
  change("PATCH", "/api/books/:book", ({ world, params, body: { details, ...rest } }) => {
    const index = findIndex(world, params.book);
    const before = world.books.books[index]!;
    // A book that leaves the ones that are read loses its day
    const day = rest.state === undefined || rest.state === "read" ? before.finished_on : null;
    const book = settle(world, { ...before, finished_on: day, ...(details as object), ...rest });
    world.books.books[index] = book;
    return book;
  }),
  change("DELETE", "/api/books/:book", ({ world, params }) => {
    world.books.books.splice(findIndex(world, params.book), 1);
    return {};
  }, 204),
];
