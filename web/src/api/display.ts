// What the pages ask of the display besides its settings, and the addresses of the pictures it draws.
import { send, type Method } from "./client";
import { useSettings } from "./settings";
import { useFollowPanel } from "./status";
import type { Condition, Layout, Piece, SlideshowAction, Widget } from "./types";

interface DisplayActions {
  /**
   * Shows a layout now and keeps it as the chosen one. It switches the display on if it was off, and stands over
   * the schedule until its next change.
   */
  showLayout: (layout: Layout) => Promise<void>;
  /** Pauses the slideshow, or steps through it. */
  steerSlideshow: (action: SlideshowAction) => Promise<void>;
  /** Plays a special day's piece now. */
  playPiece: (piece: Piece) => Promise<void>;
  /** Ends the piece that is playing. */
  stopPiece: () => Promise<void>;
}

/**
 * What the display can be told to do at once. Each is done when the panel shows it and the status says so. A refusal
 * is thrown as an ApiError, to be shown where it was asked, or with notifyError.
 */
export const useDisplayActions = (): DisplayActions => {
  const followPanel = useFollowPanel();
  const { refresh: refreshSettings } = useSettings();

  const ask = async (method: Method, path: string, body?: object) => {
    await send(method, path, body);
    // The answer was written before the panel's next frame, so it still says what was showing
    await followPanel();
  };

  return {
    showLayout: async (layout) => {
      await send("POST", "/api/display", { layout });
      // It has saved the layout, and that it is on
      void refreshSettings();
      await followPanel();
    },
    steerSlideshow: (action) => ask("POST", "/api/display/slideshow", { action }),
    playPiece: (piece) => ask("POST", "/api/display/special", { piece }),
    stopPiece: () => ask("DELETE", "/api/display/special"),
  };
};

/**
 * The picture of a screen as the display would draw it now. The browser asks again when the version changes, such as
 * a count of the minutes or of the changes made.
 */
export const toScreenPicture = (layout: Layout, version: string | number): string =>
  `/api/art/screens/${layout}?version=${encodeURIComponent(version)}`;

/** The picture of a forest without the number of books. No setting shows in it, so it needs no version. */
export const toForestPicture = (background: string): string => `/api/art/forests/${encodeURIComponent(background)}`;

/** The picture of the garden of a year, without its clock. The version is anything that changes with the books. */
export const toGardenPicture = (year: number, version: string): string =>
  `/api/art/gardens/${year}?version=${encodeURIComponent(version)}`;

/** The picture of what a corner can hold, drawn alone. The version is as for a screen. */
export const toWidgetPicture = (widget: Widget, version: string | number): string =>
  `/api/art/widgets/${widget}?version=${encodeURIComponent(version)}`;

/** The panel's own sign for a kind of weather. */
export const toWeatherPicture = (condition: Condition, isDay: boolean): string =>
  `/api/art/weather/${condition}-${isDay ? "day" : "night"}.png`;
