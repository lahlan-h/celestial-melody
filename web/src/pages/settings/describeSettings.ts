// What each row of the Settings page says it is set to now.
import type { Settings, Spotify, Status } from "../../api/types";
import { formatCount, formatInterval } from "../../display/format";
import { nameForest, nameMiddle, readCorners, WIDGET_NAMES } from "../../display/options";
import { describeSpan } from "./schedule";
import { readUpdateNews, readUpdateState } from "./updateState";

const nameAll = (names: readonly string[]) => new Intl.ListFormat("en-GB").format(names);

export const describeCorners = (planets: Settings["planets"]): string => {
  const used = readCorners(planets).filter((widget) => widget !== "none").map((widget) => WIDGET_NAMES[widget].toLowerCase());
  return used.length === 0 ? "All four corners are empty" : `Round the ${nameMiddle(planets)}: ${nameAll(used)}`;
};

export const describeForest = ({ background, clock_shown: isClockShown }: Settings["forest"]): string =>
  `${nameForest(background)}, ${isClockShown ? "with" : "without"} a clock`;

export const describeGarden = ({ clock_shown: isClockShown, count_shown: isCountShown }: Settings["garden"]): string => {
  const written = [isClockShown && "the time", isCountShown && "the number of books"].filter((each) => each !== false);
  return written.length === 0 ? "The garden alone" : `With ${nameAll(written)}`;
};

export const describePhotos = ({ interval_seconds: seconds }: Settings["photos"]): string =>
  `A new one every ${formatInterval(seconds)}`;

export const describeSpotify = ({ configured, linked }: Spotify, music: Settings["music"]): string => {
  if (!configured) return "Not set up on this display";
  if (!linked) return "Not linked";
  return music.takes_over ? "Takes over when music plays" : "Linked";
};

/** Writes a date without its year, such as "2 March". */
const formatDay = (date: string): string =>
  // At noon, so that no zone turns it into the day before
  new Date(`${date}T12:00`).toLocaleDateString("en-GB", { day: "numeric", month: "long" });

export const describeSpecialDays = ({ birthday, anniversary }: Settings["special_days"]): string =>
  [birthday && `Birthday ${formatDay(birthday)}`, anniversary && `Anniversary ${formatDay(anniversary)}`]
    .filter(Boolean)
    .join(", ") || "Add a birthday or an anniversary";

export const describeSchedule = (
  { enabled, entries }: Settings["schedule"],
  isTwentyFourHour: boolean,
): string => {
  if (!enabled || entries.length === 0) return "The display stays on all day";
  const night = entries.find(({ show }) => show === "off");
  return night ? `Off from ${describeSpan(night, isTwentyFourHour)}` : `${formatCount(entries.length, "time")} set`;
};

export const describePlaceAndUnits = ({ weather, clock }: Settings): string =>
  [
    weather.place?.name ?? "No place chosen",
    weather.units === "celsius" ? "°C" : "°F",
    clock.twenty_four_hour ? "24-hour time" : "12-hour time",
  ].join(", ");

export const describeSoftware = ({ updater, version }: Pick<Status, "updater" | "version">): string => {
  if (readUpdateNews(updater) === "failed") return "The last update didn't install";
  const state = readUpdateState(updater);
  switch (state.kind) {
    case "installing":
      return "Installing an update";
    case "reverting":
      return "Going back to the version before";
    case "available":
      return `Version ${state.version} is ready to install`;
    case "up-to-date":
      return `Version ${version}, up to date`;
    default:
      return `Version ${version}`;
  }
};
