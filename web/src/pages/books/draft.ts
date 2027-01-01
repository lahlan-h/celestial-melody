// What the form of a book starts with travels in the details of its sheet, which are strings.
import type { BookDraft } from "../../api/books";
import type { Book, BookState } from "../../api/types";
import type { Choice } from "../../components/SelectRow";
import type { SheetProps } from "../../sheets";

/** The display's limits. */
export const LONGEST_TITLE = 200;
export const LONGEST_AUTHOR = 120;
export const LARGEST_TARGET = 500;

/** The three lists, in the order they are offered. */
export const STATE_CHOICES: readonly Choice<BookState>[] = [
  { value: "read", name: "Read" },
  { value: "reading", name: "Reading now" },
  { value: "planned", name: "Planning to read" },
];

/** Writes a book for its sheet. One that is not on the display yet has no id. */
export const writeDetails = (book: Partial<Omit<Book, "added_at">>): SheetProps["details"] =>
  Object.fromEntries(
    Object.entries(book)
      .filter(([, value]) => value !== null)
      .map(([name, value]) => [name, String(value)]),
  );

/** Reads the form's first content back. A new book counts as read, which is what opens a flower. */
export const readDraft = (details: SheetProps["details"]): BookDraft => ({
  title: details.title ?? "",
  author: details.author ?? "",
  first_published: details.first_published === undefined ? null : Number(details.first_published),
  state: STATE_CHOICES.find(({ value }) => value === details.state)?.value ?? "read",
  finished_on: details.finished_on ?? null,
});
