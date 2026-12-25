import { useState } from "react";

import styles from "./Field.module.css";
import type { Choice } from "./SelectRow";

interface DateMenusProps {
  label: string;
  /** "YYYY-MM-DD", or empty while none is set. */
  value: string;
  /** Called with a whole date only. */
  setValue: (value: string) => void;
  firstYear: number;
  lastYear: number;
}

interface PartMenuProps {
  name: string;
  choices: readonly Choice<string>[];
  value: string;
  setValue: (value: string) => void;
}

/** The parts as they are written in a date, each empty until it is chosen. */
interface DateParts {
  year: string;
  month: string;
  day: string;
}

const NOTHING_CHOSEN: DateParts = { year: "", month: "", day: "" };
const MONTHS_IN_YEAR = 12;
const LONGEST_MONTH_DAYS = 31;
/** Offers 29 February for as long as no year is chosen. */
const ANY_LEAP_YEAR = 2000;

const toTwoDigits = (number: number) => String(number).padStart(2, "0");

const MONTHS: readonly Choice<string>[] = Array.from({ length: MONTHS_IN_YEAR }, (_, index) => ({
  value: toTwoDigits(index + 1),
  name: new Date(2000, index).toLocaleDateString("en-GB", { month: "long" }),
}));

const splitDate = (date: string): DateParts => {
  const [year = "", month = "", day = ""] = date.split("-");
  return { year, month, day };
};

const countDays = ({ year, month }: DateParts): number =>
  // Day 0 of the month after it is the last day of the month
  month ? new Date(Number(year || ANY_LEAP_YEAR), Number(month), 0).getDate() : LONGEST_MONTH_DAYS;

const PartMenu = ({ name, choices, value, setValue }: PartMenuProps) => (
  <select
    className={value ? styles.part : `${styles.part} ${styles.unchosen}`}
    aria-label={name}
    value={value}
    onChange={(event) => setValue(event.target.value)}
  >
    {!value && (
      <option value="" disabled>
        {name}
      </option>
    )}
    {choices.map((choice) => (
      <option key={choice.value} value={choice.value}>
        {choice.name}
      </option>
    ))}
  </select>
);

/** A date as three menus in one box, for iOS: its own date picker closes before the day can be chosen. */
const DateMenus = ({ label, value, setValue, firstYear, lastYear }: DateMenusProps) => {
  const [unfinished, setUnfinished] = useState(NOTHING_CHOSEN);
  const parts = value ? splitDate(value) : unfinished;

  const days = Array.from({ length: countDays(parts) }, (_, index) => ({
    value: toTwoDigits(index + 1),
    name: String(index + 1),
  }));
  const years = Array.from({ length: lastYear - firstYear + 1 }, (_, index) => {
    const year = String(lastYear - index);
    return { value: year, name: year };
  });

  const choose = (chosen: Partial<DateParts>) => {
    const next = { ...parts, ...chosen };
    if (next.day) next.day = toTwoDigits(Math.min(Number(next.day), countDays(next)));
    const isWhole = Boolean(next.year && next.month && next.day);
    setUnfinished(isWhole ? NOTHING_CHOSEN : next);
    if (isWhole) setValue(`${next.year}-${next.month}-${next.day}`);
  };

  return (
    <div className={styles.field} role="group" aria-label={label}>
      <span aria-hidden="true">{label}</span>
      <div className={`${styles.box} ${styles.parts}`}>
        <PartMenu name="Day" choices={days} value={parts.day} setValue={(day) => choose({ day })} />
        <PartMenu name="Month" choices={MONTHS} value={parts.month} setValue={(month) => choose({ month })} />
        <PartMenu name="Year" choices={years} value={parts.year} setValue={(year) => choose({ year })} />
      </div>
    </div>
  );
};

export default DateMenus;
