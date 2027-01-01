import type {
  ClockColor,
  ClockPosition,
  ClockSize,
  Corners,
  CountdownCorner,
  Layout,
  Piece,
  PlanetsView,
  ScheduleEntry,
  Settings,
  Widget,
} from "../api/types";
import type { Choice } from "../components/SelectRow";
import { capitalise } from "./format";

/** The layouts as the dashboard names them, everywhere it names one. */
export const LAYOUT_NAMES: Record<Layout, string> = {
  planets: "Planets",
  weather: "Weather",
  forest: "Forest",
  garden: "Garden",
  photos: "Photos",
  "now-playing": "Music",
};

/** The layouts in the middle of a sentence, as in "Showing the planets." */
export const LAYOUT_PHRASES: Record<Layout, string> = {
  planets: "the planets",
  weather: "the weather",
  forest: "the forest",
  garden: "the garden",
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

/** What the Planets screen can have in its middle. */
export const PLANETS_VIEW_CHOICES: readonly Choice<PlanetsView>[] = [
  { value: "planets", name: "The planets" },
  { value: "galaxy", name: "The galaxy" },
];

/** What the Planets screen has in its middle, for the middle of a sentence. A display of the version before says nothing of it. */
export const nameMiddle = ({ view }: Settings["planets"]): PlanetsView => (view === "galaxy" ? "galaxy" : "planets");

/** What a corner of the Planets screen can hold, in the order it is offered. */
export const WIDGET_NAMES: Record<Widget, string> = {
  date: "Date",
  temperature: "Temperature",
  weather: "Weather",
  "high-low": "High and low",
  sunrise: "Sunrise",
  sunset: "Sunset",
  moon: "Moon phase",
  "books-read": "Books read",
  "books-target": "Target read",
  "books-left": "Books to go",
  none: "Empty",
};

export const WIDGETS = Object.keys(WIDGET_NAMES) as Widget[];

/** Whether something stays dark in its corner until the display knows where it is. */
export const needsPlace = (widget: Widget): boolean => !["none", "date", "moon"].includes(widget) && !isOfBooks(widget);

/** Whether something in a corner counts books. */
export const isOfBooks = (widget: Widget): boolean => widget.startsWith("books-");

/** Whether something stays dark in its corner until there is a target for the year. */
export const needsTarget = (widget: Widget): boolean => isOfBooks(widget) && widget !== "books-read";

/**
 * What the four corners show, with the widgets that count books where they stand in place of another. A display of the
 * version before says nothing of those.
 */
export const readCorners = ({ corners, book_corners: ofBooks }: Settings["planets"]): Corners =>
  corners.map((widget, index) => {
    const inPlace = ofBooks?.[index] ?? "none";
    return inPlace === "none" ? widget : inPlace;
  }) as unknown as Corners;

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

/** Where the forest's clock can stand, row by row from the top. */
export const CLOCK_POSITION_NAMES: Record<ClockPosition, string> = {
  "top-left": "Top left",
  top: "Top",
  "top-right": "Top right",
  left: "Left",
  middle: "Middle",
  right: "Right",
  "bottom-left": "Bottom left",
  bottom: "Bottom",
  "bottom-right": "Bottom right",
};

export const CLOCK_POSITIONS = Object.keys(CLOCK_POSITION_NAMES) as ClockPosition[];

export const CLOCK_SIZES: readonly Choice<ClockSize>[] = [
  { value: "small", name: "Small" },
  { value: "medium", name: "Medium" },
  { value: "large", name: "Large" },
];

/** The colours of the forest's clock, each with about what the panel's lamps look like in it. */
export const CLOCK_COLORS: Record<ClockColor, { name: string; css: string }> = {
  cream: { name: "Cream", css: "#FFE8C8" },
  white: { name: "White", css: "#FFFFFF" },
  gold: { name: "Gold", css: "#FFBE28" },
  ember: { name: "Ember", css: "#FF7020" },
  leaf: { name: "Leaf", css: "#88F054" },
  aqua: { name: "Aqua", css: "#48E2E8" },
  rose: { name: "Rose", css: "#FF7C9E" },
  lilac: { name: "Lilac", css: "#BC9CFF" },
};

/** Makes a forest's title from its name: "Moonlit hollow" from "moonlit-hollow". */
export const nameForest = (background: string): string => capitalise(background.replaceAll("-", " "));

/** The pieces for special days, by the day. */
export const PIECE_NAMES: Record<Piece, string> = {
  birthday: "Birthday",
  anniversary: "Anniversary",
  valentines: "Valentine's Day",
  "new-year": "New Year",
};
