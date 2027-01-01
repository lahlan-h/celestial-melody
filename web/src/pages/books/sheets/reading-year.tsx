import { useEffect } from "react";

import { toYearPath, useBooks } from "../../../api/books";
import { toGardenPicture } from "../../../api/display";
import type { YearOfBooks } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import LedPicture from "../../../components/LedPicture";
import Note from "../../../components/Note";
import Placeholder from "../../../components/Placeholder";
import Sheet from "../../../components/Sheet";
import WhenLoaded from "../../../components/WhenLoaded";
import type { SheetProps } from "../../../sheets";
import BookRow from "../BookRow";
import { describePastYear } from "../describeReading";
import styles from "./reading-year.module.css";

/** A year that is over: its garden as it was on the last night, and the books that grew it. */
const ReadingYear = ({ details }: SheetProps) => {
  const resource = useResource<YearOfBooks>(toYearPath(details.year!));
  const { refresh } = resource;
  const { data: books } = useBooks();

  // A book that is changed from here can leave this year
  useEffect(() => void refresh(), [books, refresh]);

  return (
    <Sheet title={`The garden of ${details.year}`}>
      <WhenLoaded
        resource={resource}
        failure="This year couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={4} />}
        isPart
      >
        {({ year, target, books: read }) => (
          <>
            <div className={styles.picture}>
              <LedPicture src={toGardenPicture(year, `${read.length}-${target}`)} alt="" />
            </div>
            <Note>{describePastYear({ year, target, read: read.length })}.</Note>
            <ul>
              {read.map((book) => (
                <BookRow key={book.id} book={book} />
              ))}
            </ul>
          </>
        )}
      </WhenLoaded>
    </Sheet>
  );
};

export default ReadingYear;
