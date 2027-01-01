import type { Corners, Settings, Widget } from "../../api/types";
import { isOfBooks, readCorners } from "../../display/options";

interface Placed {
  corners: Corners;
  /** The corner that got what was here before, or null when none did. */
  swappedWith: number | null;
}

/** Puts something in a corner. If another corner has it already the two swap, so that nothing is shown twice. */
export const placeWidget = (corners: Corners, corner: number, widget: Widget): Placed => {
  const other = corners.findIndex((each, index) => index !== corner && each === widget);
  const swappedWith = widget === "none" || other === -1 ? null : other;
  const placed = corners.map((each, index) => {
    if (index === corner) return widget;
    return index === swappedWith ? corners[corner]! : each;
  });
  return { corners: placed as unknown as Corners, swappedWith };
};

interface Filled extends Pick<Settings["planets"], "corners" | "book_corners"> {
  swappedWith: number | null;
}

/**
 * Puts something in a corner, as placeWidget does, and writes it as the settings keep it: what counts books stands in
 * a list of its own, and the corner remembers what it held before. A version without books then still fills all four.
 */
export const fillCorner = (planets: Settings["planets"], corner: number, widget: Widget): Filled => {
  const placed = placeWidget(readCorners(planets), corner, widget);
  return {
    corners: placed.corners.map((each, index) =>
      isOfBooks(each) ? planets.corners[index]! : each,
    ) as unknown as Corners,
    book_corners: placed.corners.map((each) => (isOfBooks(each) ? each : "none")) as unknown as Corners,
    swappedWith: placed.swappedWith,
  };
};
