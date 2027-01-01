import type { DisplayStatus, Layout, Piece, Settings, Spotify, Weather } from "../../api/types";
import { findScheduleEntry } from "../../display/showing";
import { formatTime, readTime } from "../../display/format";
import { LAYOUT_NAMES, nameMiddle } from "../../display/options";
import { isShownByDisplay } from "../weather/describeWeather";

/** Words of the sentence that open a sheet. */
export interface Link {
  text: string;
  sheet: "planets" | "forest" | "garden" | "albums" | "photo-settings" | "place" | "schedule" | "spotify" | "device";
}

export type SentencePart = string | Link;

export interface HomeFacts {
  display: DisplayStatus;
  /** The display's own time, as status.time.now has it. */
  now: string;
  settings: Settings;
  /** What the switch says, which can be a moment ahead of the status. */
  isOn: boolean;
  /** The names of the chosen albums that have photos. Undefined until they are known. */
  albumNames: readonly string[] | undefined;
  /** The names of the chosen albums that have none, likewise. */
  emptyAlbumNames: readonly string[] | undefined;
  /** Undefined until it is known. It is only needed while music is showing. */
  spotify: Spotify | undefined;
  /** Undefined until it is known. It is only needed while the weather is showing. */
  weather: Weather | undefined;
}

const PIECE_PHRASES: Record<Piece, string> = {
  birthday: "birthday",
  anniversary: "anniversary",
  valentines: "Valentine's Day",
  "new-year": "New Year",
};

const isLayout = (showing: DisplayStatus["showing"]): showing is Layout => showing in LAYOUT_NAMES;

/** The layout whose turn it is: of a display that is off, or busy with something else, the one it goes back to. */
export const findLayout = ({ showing, because, layout }: DisplayStatus): Layout => {
  // The planets only stand in for the photos then
  if (because === "no-photos") return "photos";
  // The weather is only looked ahead at, and gives way again
  if (because === "forecast") return layout;
  return isLayout(showing) ? showing : layout;
};

// A track can have a name longer than the page
const MOST_LETTERS = 32;
const shorten = (name: string): string => {
  const letters = [...name];
  return letters.length > MOST_LETTERS ? `${letters.slice(0, MOST_LETTERS - 1).join("").trimEnd()}…` : name;
};

const HALF_A_DAY_MS = 12 * 3_600_000;

/** Writes when the schedule changes next, which is within a day. Of a time that has been today it names the day. */
const describeChange = (until: string, { now, settings }: HomeFacts): Link => {
  const time = formatTime(readTime(until), settings.clock.twenty_four_hour);
  const isOnAnotherDay = until.slice(0, 10) !== now.slice(0, 10);
  // Nobody takes the 7 am that follows an evening for this morning's
  const isFarOff = Date.parse(until) - Date.parse(now) > HALF_A_DAY_MS;
  return { text: isOnAnotherDay && isFarOff ? `${time} tomorrow` : time, sheet: "schedule" };
};

/** How the sentence goes on after what is showing: until when, and then the full stop. */
const describeEnd = (facts: HomeFacts): SentencePart[] => {
  const { display, now, settings } = facts;
  const overruled = display.by_hand ? findScheduleEntry(settings.schedule.entries, readTime(now)) : undefined;
  if (overruled?.show === "off") {
    const end = formatTime(overruled.to, settings.clock.twenty_four_hour);
    return [", though it's meant to be off until ", { text: end, sheet: "schedule" }, "."];
  }
  if (display.until === null) return ["."];
  return [display.then === "off" ? ". Off at " : " until ", describeChange(display.until, facts), "."];
};

/** The Planets screen by what it has in its middle, which opens its sheet. */
const linkPlanets = (settings: Settings): Link => ({ text: nameMiddle(settings.planets), sheet: "planets" });

const describePhotos = ({ display, settings, albumNames = [] }: HomeFacts): SentencePart[] => {
  if (display.paused) {
    return display.photo
      ? ["Paused on a photo from ", { text: display.photo.album_name, sheet: "albums" }]
      : ["Paused on a ", { text: "photo", sheet: "albums" }];
  }
  const photos: Link = { text: "photos", sheet: "photo-settings" };
  // The version before this one says nothing of it, and a page can meet that version when the display goes back
  if (display.between) {
    const between: Link = display.between === "planets" ? linkPlanets(settings) : { text: display.between, sheet: "place" };
    return ["Showing the ", between, " between ", photos];
  }
  const [only] = albumNames;
  if (only === undefined) return ["Showing ", photos];
  const from = albumNames.length === 1 ? only : `${albumNames.length}\u00a0albums`;
  return ["Showing ", photos, " from ", { text: from, sheet: "albums" }];
};

const describeMusic = (facts: HomeFacts): SentencePart[] => {
  const { spotify } = facts;
  const link: Link = { text: "Spotify", sheet: "spotify" };
  if (!spotify) return ["Showing ", { text: "music", sheet: "spotify" }, ...describeEnd(facts)];
  if (!spotify.configured) return ["Music needs ", link, ", which isn't set up."];
  if (!spotify.linked) return ["Music needs ", link, ", which isn't linked yet."];
  if (!spotify.playing) return ["Waiting for ", link, " to play something", ...describeEnd(facts)];
  const { title, artist, is_playing } = spotify.playing;
  const by = artist === "" ? "" : ` by ${shorten(artist)}`;
  return [`${is_playing ? "Playing" : "Paused on"} ${shorten(title)}${by}, from `, link, ...describeEnd(facts)];
};

const describeWeather = (facts: HomeFacts): SentencePart[] => {
  const { settings, weather, now } = facts;
  const { place } = settings.weather;
  if (!place) return ["Choose a ", { text: "place", sheet: "place" }, " to see its weather here."];
  const link: Link = { text: place.name, sheet: "place" };
  if (weather && !isShownByDisplay(weather, Date.parse(now))) return ["There is no weather for ", link, " right now."];
  return ["Showing the weather in ", link, ...describeEnd(facts)];
};

/** Says why the planets stand in for the photos: no album is chosen, or those that are have nothing in them. */
const describeMissingPhotos = ({ settings, emptyAlbumNames = [] }: HomeFacts): SentencePart[] => {
  const planets: SentencePart[] = ["Showing the ", linkPlanets(settings)];
  const [only] = emptyAlbumNames;
  if (only === undefined) return [...planets, ", because no ", { text: "photos", sheet: "albums" }, " are chosen."];
  if (emptyAlbumNames.length === 1) return [...planets, ", because ", { text: only, sheet: "albums" }, " is empty."];
  return [...planets, ", because the ", { text: "albums", sheet: "albums" }, " you chose are empty."];
};

/** Says what the display is doing, why where that is a surprise, and until when. */
export const describeHome = (facts: HomeFacts): SentencePart[] => {
  const { display, isOn } = facts;
  if (display.because === "heat") {
    return ["The display got too warm and switched itself off. It comes back when it has cooled."];
  }
  if (display.showing === "off" && display.until !== null) {
    return ["The display is off until ", describeChange(display.until, facts), "."];
  }
  if (display.showing === "off" || !isOn) return ["The display is off."];

  if (display.because === "forecast") {
    return ["Showing the forecast that somebody is looking through. It goes away by itself."];
  }

  switch (display.showing) {
    case "special":
      return [display.piece ? `Playing the ${PIECE_PHRASES[display.piece]} surprise.` : "Playing a surprise."];
    case "test":
      return ["Showing a ", { text: "test pattern", sheet: "device" }, "."];
    case "setup":
      return ["Showing the QR code that opens this page. It goes away by itself."];
    case "now-playing":
      return describeMusic(facts);
    case "photos":
      return [...describePhotos(facts), ...describeEnd(facts)];
    case "weather":
      return describeWeather(facts);
    case "forest":
      return ["Showing the ", { text: "forest", sheet: "forest" }, ...describeEnd(facts)];
    case "garden":
      return ["Showing the ", { text: "garden", sheet: "garden" }, ...describeEnd(facts)];
    case "planets":
      return display.because === "no-photos"
        ? describeMissingPhotos(facts)
        : ["Showing the ", linkPlanets(facts.settings), ...describeEnd(facts)];
  }
};
