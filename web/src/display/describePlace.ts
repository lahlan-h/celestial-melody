import type { Place } from "../api/types";

/** Says where a place is, such as "Victoria, Australia". A small country can have no region. */
export const describePlace = ({ region, country }: Place): string =>
  [region, country].filter((part) => part !== "").join(", ");
