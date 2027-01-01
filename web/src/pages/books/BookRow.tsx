import type { Book } from "../../api/types";
import TextButton from "../../components/TextButton";
import { openSheet } from "../../router/sheets";
import styles from "./BookRow.module.css";
import { describeBook } from "./describeReading";
import { writeDetails } from "./draft";

interface BookRowProps {
  book: Book;
  /** What is usually done with a book of this list, such as "Finished". */
  next?: { text: string; action: () => void };
}

/** A book, which opens its form, and the one step it usually takes from here. */
const BookRow = ({ book, next }: BookRowProps) => {
  const { added_at: _, ...known } = book;
  const note = describeBook(book);

  return (
    <li className={styles.row} data-line>
      <button type="button" className={styles.open} onClick={() => openSheet("book", writeDetails(known))}>
        <span className={styles.title}>{book.title}</span>
        {note && <span className={styles.note}>{note}</span>}
      </button>
      {next && <TextButton text={next.text} label={`${next.text}: ${book.title}`} action={next.action} />}
    </li>
  );
};

export default BookRow;
