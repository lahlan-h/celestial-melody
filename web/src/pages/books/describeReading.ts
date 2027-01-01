import type { Books } from "../../api/types";
import { formatCount } from "../../display/format";

interface Reading {
  text: string;
  /** What follows of the target, which can be tapped, and then a full stop. */
  target?: string;
}

/** Says how a year of reading goes, with what it comes to against its target where it has one. */
export const describeReading = ({ year, target, read }: { year: number | null; target: number | null; read: number }): Reading => {
  if (year === null) return { text: "No books yet." };
  const count = read === 0 ? `No books read in ${year} yet` : `${formatCount(read, "book")} read in ${year}`;
  if (target === null) return { text: `${count}.` };
  const named = `target of ${target}`;
  if (read < target) return { text: `${count}, towards your `, target: named };
  return read === target
    ? { text: `${count}, which meets your `, target: named }
    : { text: `${count}, ${read - target} over your `, target: named };
};

/** A past year on its row, such as "18 books read of 24". */
export const describePastYear = ({ target, read }: Books["years"][number]): string => {
  const count = read === 0 ? "No books read" : `${formatCount(read, "book")} read`;
  return target === null ? count : `${count}, target of ${target}`;
};

/** Writes the day a book was finished, such as "3 March". */
const formatDay = (date: string): string =>
  // At noon, so that no zone turns it into the day before
  new Date(`${date}T12:00`).toLocaleDateString("en-GB", { day: "numeric", month: "long" });

/** What is known of a book besides its title, such as "Jane Austen, finished 3 March". */
export const describeBook = ({ author, finished_on: day }: { author: string; finished_on: string | null }): string =>
  [author, day && `finished ${formatDay(day)}`].filter(Boolean).join(", ");
