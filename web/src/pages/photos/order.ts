/** The list with one of its items moved to another place. */
export const moveItem = <T>(items: readonly T[], from: number, to: number): T[] => {
  const moved = [...items];
  moved.splice(to, 0, ...moved.splice(from, 1));
  return moved;
};

/** Where the item at `index` stands while the one at `from` is held over the place `to`. */
export const placeWhileMoving = (index: number, from: number, to: number): number => {
  if (index === from) return to;
  if (from < index && index <= to) return index - 1;
  if (to <= index && index < from) return index + 1;
  return index;
};

export interface GridShape {
  columns: number;
  /** The side of a square, and the space between two. */
  cell: number;
  gap: number;
  count: number;
}

/** The place under a point counted from the grid's top left corner. A point outside gives the nearest place. */
export const findPlace = (x: number, y: number, { columns, cell, gap, count }: GridShape): number => {
  const step = cell + gap;
  const column = clamp(Math.floor((x + gap / 2) / step), 0, columns - 1);
  const row = Math.max(0, Math.floor((y + gap / 2) / step));
  return clamp(row * columns + column, 0, count - 1);
};

const clamp = (value: number, low: number, high: number) => Math.min(Math.max(value, low), high);
