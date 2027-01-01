import { toApiError } from "../../api/client";
import { moveBook, useBooks } from "../../api/books";
import { toGardenPicture, useDisplayActions } from "../../api/display";
import { useStatus } from "../../api/status";
import type { Book, Books, BookState } from "../../api/types";
import Actions from "../../components/Actions";
import LedPicture from "../../components/LedPicture";
import Note from "../../components/Note";
import OpenRow from "../../components/OpenRow";
import Placeholder from "../../components/Placeholder";
import PrimaryButton from "../../components/PrimaryButton";
import RowGroup from "../../components/RowGroup";
import Sentence from "../../components/Sentence";
import TextButton from "../../components/TextButton";
import WhenLoaded from "../../components/WhenLoaded";
import Word from "../../components/Word";
import { notify, notifyError } from "../../messages";
import { openSheet } from "../../router/sheets";
import BookRow from "./BookRow";
import styles from "./Books.module.css";
import { describePastYear, describeReading } from "./describeReading";

/** The books of this year and the garden they grow, and the way to the years before. */
const BooksPage = () => {
  const books = useBooks();

  return (
    <WhenLoaded
      resource={books}
      failure="Your books couldn't be loaded."
      placeholder={<Placeholder kind="rows" count={5} />}
    >
      {(all) => <Lists books={all} />}
    </WhenLoaded>
  );
};

/** Moves a book to its next list, with the way back. */
const move = async ({ id, state }: Book, next: BookState, message: string) => {
  try {
    await moveBook(id, next);
    notify(message, () => void moveBook(id, state).catch((error: unknown) => notifyError(toApiError(error))));
  } catch (error) {
    notifyError(toApiError(error));
  }
};

const Lists = ({ books }: { books: Books }) => {
  const { year, target, read, reading, planned, years } = books;
  const { text, target: targetWords } = describeReading({ year, target, read: read.length });
  const isEmpty = read.length + reading.length + planned.length === 0;

  return (
    <>
      <Sentence isLive>
        {text}
        {targetWords && (
          <Word action={() => openSheet("reading-target")} stop=".">
            {targetWords}
          </Word>
        )}
      </Sentence>
      {year !== null && <Garden year={year} version={`${read.length}-${reading.length}-${target}`} />}
      <Actions>
        <PrimaryButton text="Add a book" action={() => openSheet("add-book")} />
        {target === null && <TextButton text="Set a target" action={() => openSheet("reading-target")} />}
      </Actions>
      {isEmpty && (
        <Note>Each book you finish opens a flower in the garden and lights a star above it.</Note>
      )}

      {reading.length > 0 && (
        <RowGroup title="Reading now">
          <ul>
            {reading.map((book) => (
              <BookRow
                key={book.id}
                book={book}
                next={{ text: "Finished", action: () => void move(book, "read", "Book finished") }}
              />
            ))}
          </ul>
        </RowGroup>
      )}
      {planned.length > 0 && (
        <RowGroup title="Planning to read">
          <ul>
            {planned.map((book) => (
              <BookRow
                key={book.id}
                book={book}
                next={{ text: "Start", action: () => void move(book, "reading", "Book started") }}
              />
            ))}
          </ul>
        </RowGroup>
      )}
      {read.length > 0 && (
        <RowGroup title={`Read in ${year}`}>
          <ul>
            {read.map((book) => (
              <BookRow key={book.id} book={book} />
            ))}
          </ul>
        </RowGroup>
      )}
      {years.length > 0 && (
        <RowGroup title="Other years">
          {years.map((each) => (
            <OpenRow
              key={each.year}
              name={String(each.year)}
              note={describePastYear(each)}
              action={() => openSheet("reading-year", { year: String(each.year) })}
            />
          ))}
        </RowGroup>
      )}
    </>
  );
};

/** The garden as it stands, and the way to have it on the display. */
const Garden = ({ year, version }: { year: number; version: string }) => {
  const isShowing = useStatus().data?.display.showing === "garden";
  const { showLayout } = useDisplayActions();

  return (
    <div className={styles.garden} data-line>
      <div className={styles.picture}>
        <LedPicture src={toGardenPicture(year, version)} alt={`The garden of ${year}`} />
      </div>
      {!isShowing && (
        <TextButton
          text="Show it on the display"
          action={() => void showLayout("garden").catch((error: unknown) => notifyError(toApiError(error)))}
        />
      )}
    </div>
  );
};

export default BooksPage;
