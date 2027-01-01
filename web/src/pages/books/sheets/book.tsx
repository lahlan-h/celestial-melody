import { useState } from "react";
import type { FormEvent } from "react";

import { addBook, changeBook, removeBook, type BookDraft } from "../../../api/books";
import { toApiError } from "../../../api/client";
import { useStatus } from "../../../api/status";
import Actions from "../../../components/Actions";
import DateBox from "../../../components/DateBox";
import Field from "../../../components/Field";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import SelectField from "../../../components/SelectField";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import { notify, notifyError } from "../../../messages";
import { closeSheets } from "../../../router/sheets";
import type { SheetProps } from "../../../sheets";
import { LONGEST_AUTHOR, LONGEST_TITLE, readDraft, STATE_CHOICES } from "../draft";

const YEAR_DIGITS = 4;

/** What the display says of such a day itself, once it knows which day it is. */
const FINISHED_AHEAD = "The day you finished a book can't be in the future.";
const DAY_MISSING = "Choose the day you finished it.";

/** The day by the phone's own calendar, "YYYY-MM-DD". */
const readDayOfPhone = () => {
  const now = new Date();
  const parts = [now.getFullYear(), now.getMonth() + 1, now.getDate()];
  return parts.map((part) => String(part).padStart(2, "0")).join("-");
};

/** Everything about one book: a new one, found or typed in, or one that is on the display already. */
const BookSheet = ({ details }: SheetProps) => (
  // While it slides away another book can be opened on it, which must not get what was typed for the one before
  <BookForm key={JSON.stringify(details)} details={details} />
);

const BookForm = ({ details }: SheetProps) => {
  const { id } = details;
  const leave = useLeaveSheet();
  const time = useStatus().data?.time;
  // A display that does not know the day yet has the owner choose it, and cannot tell a year that was mistyped
  const today = time?.synced ? time.now.slice(0, 10) : undefined;
  const latest = today ?? readDayOfPhone();
  const [draft, setDraft] = useState(() => readDraft(details));
  const [underWay, setUnderWay] = useState<"save" | "remove" | null>(null);
  const [problem, setProblem] = useState("");
  const isBusy = underWay !== null;
  const finishedOn = draft.finished_on ?? today ?? "";
  const title = draft.title.trim();

  const change = (patch: Partial<BookDraft>) => {
    setDraft({ ...draft, ...patch });
    setProblem("");
  };

  const run = async (action: "save" | "remove", work: () => Promise<unknown>, onDone: () => void) => {
    setUnderWay(action);
    setProblem("");
    try {
      await work();
      onDone();
    } catch (error) {
      setProblem(toApiError(error).message);
    }
    setUnderWay(null);
  };

  const submit = (event: FormEvent) => {
    event.preventDefault();
    if (isBusy || title === "") return;
    const book = {
      ...draft,
      title,
      author: draft.author.trim(),
      finished_on: draft.state === "read" ? finishedOn || null : null,
    };
    // A box for a date is empty as well while a part of the date is missing
    if (draft.state === "read" && book.finished_on === null) return setProblem(DAY_MISSING);
    if (book.finished_on !== null && book.finished_on > latest) return setProblem(FINISHED_AHEAD);
    if (id === undefined) void run("save", () => addBook(book), closeSheets);
    else void run("save", () => changeBook(id, readDraft(details), book), leave);
  };

  const remove = (bookId: string) => {
    const book = readDraft(details);
    void run("remove", () => removeBook(bookId), () => {
      closeSheets();
      notify("Book removed", () => void addBook(book).catch((error: unknown) => notifyError(toApiError(error))));
    });
  };

  return (
    <Sheet title={id === undefined ? "Add this book" : "Change this book"} exit="cancel">
      <form noValidate onSubmit={submit}>
        <Field
          type="text"
          label="Title"
          value={draft.title}
          setValue={(typed) => change({ title: typed })}
          maxLength={LONGEST_TITLE}
          disabled={isBusy}
        />
        <Field
          type="text"
          label="Author"
          value={draft.author}
          setValue={(author) => change({ author })}
          maxLength={LONGEST_AUTHOR}
          disabled={isBusy}
        />
        <Field
          type="digits"
          label="Year it came out"
          value={draft.first_published === null ? "" : String(draft.first_published)}
          setValue={(year) => change({ first_published: year === "" ? null : Number(year) })}
          maxLength={YEAR_DIGITS}
          disabled={isBusy}
        />
        <SelectField
          label="List"
          choices={STATE_CHOICES}
          value={draft.state}
          setValue={(state) => change({ state })}
          disabled={isBusy}
        />
        {draft.state === "read" && (
          <DateBox
            label="Finished on"
            latest={latest}
            value={finishedOn}
            setValue={(day) => change({ finished_on: day })}
          />
        )}
        <Problem text={problem} />
        <Actions>
          <PrimaryButton
            text={id === undefined ? "Add" : "Save"}
            busyText="Saving…"
            isBusy={underWay === "save"}
            disabled={isBusy || title === ""}
          />
          {id !== undefined && (
            <TextButton
              text="Remove"
              busyText="Removing…"
              isBusy={underWay === "remove"}
              disabled={isBusy}
              isDanger
              action={() => remove(id)}
            />
          )}
        </Actions>
      </form>
    </Sheet>
  );
};

export default BookSheet;
