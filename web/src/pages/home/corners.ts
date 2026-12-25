import type { Corners, Widget } from "../../api/types";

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
