import { useState } from "react";

import Field from "./Field";
import styles from "./Field.module.css";
import TextButton from "./TextButton";

interface DateFieldProps {
  label: string;
  /** "YYYY-MM-DD", or null while none is set. */
  date: string | null;
  setDate: (date: string | null) => void;
  /** The last date that can be picked. */
  latest?: string;
}

/** A date that can be left empty. It is kept once the box is left, because it is not whole until its last digit. */
const DateField = ({ label, date, setDate, latest }: DateFieldProps) => {
  const [draft, setDraft] = useState<string | null>(null);

  const keep = () => {
    if (draft === null) return;
    setDraft(null);
    if (draft !== (date ?? "")) setDate(draft || null);
  };

  return (
    <form
      className={styles.dated}
      onSubmit={(event) => {
        event.preventDefault();
        keep();
      }}
    >
      <Field type="date" label={label} latest={latest} value={draft ?? date ?? ""} setValue={setDraft} onLeave={keep} />
      {date !== null && (
        <span className={styles.clear}>
          <TextButton
            text="Clear"
            label={`Clear ${label.toLowerCase()}`}
            action={() => {
              setDraft(null);
              setDate(null);
            }}
          />
        </span>
      )}
    </form>
  );
};

export default DateField;
