import { useState } from "react";

import Field from "./Field";
import styles from "./Field.module.css";
import Problem from "./Problem";
import TextButton from "./TextButton";

interface DateFieldProps {
  label: string;
  /** "YYYY-MM-DD", or null while none is set. */
  date: string | null;
  setDate: (date: string | null) => void;
  /** The last date there can be, the display's today. */
  latest?: string;
  /** Asks for the time of day as well: the date is then "YYYY-MM-DDTHH:MM". */
  hasTime?: boolean;
}

/** The display knows none before it. */
const FIRST_YEAR = "1900";

/** A date that can be left empty. It is kept once the box is left, because it is not whole until its last digit. */
const DateField = ({ label, date, setDate, latest, hasTime = false }: DateFieldProps) => {
  const [draft, setDraft] = useState<string | null>(null);
  const [problem, setProblem] = useState("");

  const replaceDraft = (next: string | null) => {
    setDraft(next);
    setProblem("");
  };

  const keep = () => {
    if (draft === null) return;
    // What was typed stays there to be put right. A picker keeps to the limits, a keyboard does not.
    if (draft && draft < FIRST_YEAR) return setProblem(`Choose a year from ${FIRST_YEAR} on.`);
    if (draft && latest && draft > latest) return setProblem(`The ${label.toLowerCase()} can't be in the future.`);
    replaceDraft(null);
    if (draft !== (date ?? "")) setDate(draft || null);
  };

  return (
    <>
      <form
        className={styles.dated}
        onSubmit={(event) => {
          event.preventDefault();
          keep();
        }}
      >
        <Field
          type={hasTime ? "datetime-local" : "date"}
          label={label}
          latest={latest}
          value={draft ?? date ?? ""}
          setValue={replaceDraft}
          onLeave={keep}
        />
        {date !== null && (
          <span className={styles.clear}>
            <TextButton
              text="Clear"
              label={`Clear ${label.toLowerCase()}`}
              action={() => {
                replaceDraft(null);
                setDate(null);
              }}
            />
          </span>
        )}
      </form>
      <Problem text={problem} />
    </>
  );
};

export default DateField;
