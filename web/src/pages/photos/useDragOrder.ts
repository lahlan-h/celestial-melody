import { useEffect, useEffectEvent, useRef, useState } from "react";

import { findPlace } from "./order";

const HOLD_MS = 350;
// A finger is never quite still; more than this is a scroll, or with a mouse the start of a drag
const STILL_PX = 8;
// How close to the edge of the screen the page begins to scroll, clear of the tab bar, and how far it goes in
// each frame with the finger right at the edge
const EDGE_PX = 120;
const FASTEST_SCROLL_PX = 20;

export interface Drag {
  from: number;
  to: number;
}

interface DragOrderOptions {
  count: number;
  isEnabled: boolean;
  onMove: (from: number, to: number) => void;
}

interface Press {
  pointerId: number;
  isTouch: boolean;
  startX: number;
  startY: number;
  x: number;
  y: number;
  from: number;
  timer?: ReturnType<typeof setTimeout>;
}

/**
 * Lets the squares of a grid be put in another order: held for a moment with a finger, or dragged with a mouse.
 * The grid stays an ordinary one for everything else, so a finger that moves at once scrolls the page.
 */
export const useDragOrder = ({ count, isEnabled, onMove }: DragOrderOptions) => {
  const grid = useRef<HTMLUListElement>(null);
  /** The picture that follows the finger. */
  const ghost = useRef<HTMLImageElement>(null);
  const [drag, setDrag] = useState<Drag | null>(null);

  const isAllowed = useEffectEvent(() => isEnabled && count > 1);
  const drop = useEffectEvent((from: number, to: number) => onMove(from, to));
  const placeAt = useEffectEvent((x: number, y: number) => {
    const element = grid.current!;
    const { left, top } = element.getBoundingClientRect();
    const style = getComputedStyle(element);
    const columns = style.gridTemplateColumns.split(" ");
    const shape = { columns: columns.length, cell: parseFloat(columns[0]!), gap: parseFloat(style.columnGap), count };
    return findPlace(x - left, y - top, shape);
  });

  useEffect(() => {
    const element = grid.current!;
    let press: Press | null = null;
    let dragging: Drag | null = null;
    let frame = 0;
    let isClickOver = false;

    const show = (next: Drag | null) => {
      dragging = next;
      setDrag(next);
    };

    const follow = () => {
      if (!press || !dragging) return;
      const { x, y } = press;
      if (ghost.current) ghost.current.style.transform = `translate(${x}px, ${y}px) translate(-50%, -50%)`;
      const to = placeAt(x, y);
      if (to !== dragging.to) show({ ...dragging, to });
    };

    // The page scrolls for as long as the finger rests at an edge, though nothing tells of it moving
    const scrollAtEdge = () => {
      if (!press) return;
      const above = Math.max(0, EDGE_PX - press.y);
      const below = Math.max(0, press.y - (window.innerHeight - EDGE_PX));
      if (above + below > 0) window.scrollBy(0, (FASTEST_SCROLL_PX * (below - above)) / EDGE_PX);
      follow();
      frame = requestAnimationFrame(scrollAtEdge);
    };

    const pickUp = () => {
      if (!press) return;
      clearTimeout(press.timer);
      show({ from: press.from, to: press.from });
      frame = requestAnimationFrame(scrollAtEdge);
    };

    const letGo = () => {
      clearTimeout(press?.timer);
      cancelAnimationFrame(frame);
      press = null;
      if (dragging) show(null);
    };

    const onPointerDown = (event: PointerEvent) => {
      isClickOver = false;
      if (press || !event.isPrimary || event.button !== 0 || !isAllowed()) return;
      if (!(event.target as Element).closest("[data-photo]")) return;
      const { pointerId, clientX: x, clientY: y } = event;
      const isTouch = event.pointerType !== "mouse";
      press = { pointerId, isTouch, startX: x, startY: y, x, y, from: placeAt(x, y) };
      if (isTouch) press.timer = setTimeout(pickUp, HOLD_MS);
    };

    const onPointerMove = (event: PointerEvent) => {
      if (event.pointerId !== press?.pointerId) return;
      press.x = event.clientX;
      press.y = event.clientY;
      if (dragging) return follow();
      if (Math.hypot(press.x - press.startX, press.y - press.startY) < STILL_PX) return;
      if (press.isTouch) letGo();
      else pickUp();
    };

    const onPointerUp = (event: PointerEvent) => {
      if (event.pointerId !== press?.pointerId) return;
      const dropped = dragging;
      letGo();
      if (!dropped) return;
      // The browser follows a release with a click, which would open the photo
      isClickOver = true;
      if (dropped.from !== dropped.to) drop(dropped.from, dropped.to);
    };

    const onPointerCancel = (event: PointerEvent) => {
      if (event.pointerId === press?.pointerId) letGo();
    };
    const onClick = (event: MouseEvent) => {
      if (!isClickOver) return;
      isClickOver = false;
      event.preventDefault();
      event.stopPropagation();
    };
    // Once a photo is held the finger moves it, not the page
    const onTouchMove = (event: TouchEvent) => {
      if (dragging && event.cancelable) event.preventDefault();
    };
    // A held finger is also how a phone offers to save a picture
    const onContextMenu = (event: MouseEvent) => {
      if (press?.isTouch) event.preventDefault();
    };

    element.addEventListener("pointerdown", onPointerDown);
    element.addEventListener("touchmove", onTouchMove, { passive: false });
    element.addEventListener("contextmenu", onContextMenu);
    element.addEventListener("click", onClick, true);
    window.addEventListener("pointermove", onPointerMove);
    window.addEventListener("pointerup", onPointerUp);
    window.addEventListener("pointercancel", onPointerCancel);
    return () => {
      letGo();
      element.removeEventListener("pointerdown", onPointerDown);
      element.removeEventListener("touchmove", onTouchMove);
      element.removeEventListener("contextmenu", onContextMenu);
      element.removeEventListener("click", onClick, true);
      window.removeEventListener("pointermove", onPointerMove);
      window.removeEventListener("pointerup", onPointerUp);
      window.removeEventListener("pointercancel", onPointerCancel);
    };
  }, []);

  return { grid, ghost, drag };
};
