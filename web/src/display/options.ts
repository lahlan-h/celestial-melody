import type { CountdownCorner, Layout, Piece, ScheduleEntry, Widget } from "../api/types";
import type { Choice } from "../components/SelectRow";

/** The layouts as the dashboard names them, everywhere it names one. */
export const LAYOUT_NAMES: Record<Layout, string> = {
  planets: "Planets",
  weather: "Weather",
  photos: "Photos",
  "now-playing": "Music",
};

/** The layouts in the middle of a sentence, as in "Showing the planets." */
export const LAYOUT_PHRASES: Record<Layout, string> = {
  planets: "the planets",
  weather: "the weather",
  photos: "photos",
  "now-playing": "music",
};

/** In the order they are offered. */
export const LAYOUTS = Object.keys(LAYOUT_NAMES) as Layout[];

/** What a time of the schedule can show, for its form. */
export const SHOW_CHOICES: readonly Choice<ScheduleEntry["show"]>[] = [
  { value: "off", name: "Nothing, it is off" },
  ...LAYOUTS.map((layout) => ({ value: layout, name: LAYOUT_NAMES[layout] })),
];

/** What a corner of the Planets screen can hold, in the order it is offered. */
export const WIDGET_NAMES: Record<Widget, string> = {
  date: "Date",
  temperature: "Temperature",
  weather: "Weather",
  "high-low": "High and low",
  sunrise: "Sunrise",
  sunset: "Sunset",
  moon: "Moon phase",
  none: "Empty",
};

export const WIDGETS = Object.keys(WIDGET_NAMES) as Widget[];

/** Whether something stays dark in its corner until the display knows where it is. */
export const needsPlace = (widget: Widget): boolean => !["none", "date", "moon"].includes(widget);

/** The corners as Settings.planets.corners has them, for the middle of a sentence. */
export const CORNER_NAMES = ["top left", "top right", "bottom left", "bottom right"] as const;

/** Where the Christmas countdown can stand: nowhere, then the corners in the order of CORNER_NAMES. */
export const COUNTDOWN_CHOICES: readonly Choice<CountdownCorner>[] = [
  { value: "none", name: "Off" },
  { value: "top-left", name: "Top left" },
  { value: "top-right", name: "Top right" },
  { value: "bottom-left", name: "Bottom left" },
  { value: "bottom-right", name: "Bottom right" },
];

/** The pieces for special days, by the day. */
export const PIECE_NAMES: Record<Piece, string> = {
  birthday: "Birthday",
  anniversary: "Anniversary",
  valentines: "Valentine's Day",
  "new-year": "New Year",
};
