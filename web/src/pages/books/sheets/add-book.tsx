import { useEffect, useState } from "react";

import type { FoundBook } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import Field from "../../../components/Field";
import Note from "../../../components/Note";
import OpenRow from "../../../components/OpenRow";
import Placeholder from "../../../components/Placeholder";
import Sheet from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { openSheet } from "../../../router/sheets";
import { writeDetails } from "../draft";

// The search service answers nothing shorter
const SHORTEST_QUERY = 3;
const LONGEST_QUERY = 100;
// Long enough that a title being typed is one search rather than one for every letter
const PAUSE_MS = 500;

/** Finds a book by its title or author. Whatever the search does, the book can be typed in instead. */
const AddBook = () => {
  const [typed, setTyped] = useState("");
  const [query, setQuery] = useState("");
  const trimmed = typed.trim();
  const wanted = trimmed.length < SHORTEST_QUERY ? "" : trimmed;

  useEffect(() => {
    const pause = setTimeout(() => setQuery(wanted), PAUSE_MS);
    return () => clearTimeout(pause);
  }, [wanted]);

  const found = useResource<FoundBook[]>(query && `/api/books/search?q=${encodeURIComponent(query)}`);

  return (
    <Sheet title="Add a book" exit="cancel">
      <form
        role="search"
        onSubmit={(event) => {
          event.preventDefault();
          setQuery(wanted);
        }}
      >
        <Field
          type="search"
          label="Title or author"
          value={typed}
          setValue={setTyped}
          maxLength={LONGEST_QUERY}
          autoFocus
        />
      </form>
      {query !== "" && wanted !== "" && (
        <WhenLoaded
          resource={found}
          failure="You can still type the book in yourself."
          placeholder={<Placeholder kind="rows" count={3} />}
          isPart
        >
          {(books) =>
            books.length === 0 ? (
              <Note>No book found. Try the title alone, or type it in yourself.</Note>
            ) : (
              books.map((book, index) => (
                // Two editions can be alike in everything that is shown
                <OpenRow
                  key={index}
                  name={book.title}
                  note={[book.author, book.first_published].filter(Boolean).join(", ")}
                  action={() => openSheet("book", writeDetails(book))}
                />
              ))
            )
          }
        </WhenLoaded>
      )}
      <TextButton text="Type it in yourself" action={() => openSheet("book", { title: trimmed })} />
      <Note isSmall>The search asks Open Library on the internet. What you type in yourself stays on the display.</Note>
    </Sheet>
  );
};

export default AddBook;
