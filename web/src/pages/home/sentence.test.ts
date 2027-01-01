import { expect, test } from "vitest";

import type { DisplayStatus, Place, Settings, Spotify, Weather } from "../../api/types";
import { describeHome, findLayout, type HomeFacts } from "./sentence";

const DISPLAY: DisplayStatus = {
  showing: "planets",
  because: "chosen",
  until: null,
  then: null,
  by_hand: false,
  layout: "planets",
  paused: false,
  photo: null,
  between: "",
  piece: "",
  christmas_countdown_offered: false,
  brightness: 60,
  scene: "",
  scenes: [],
};
const HOBART = { name: "Hobart" } as Place;
const SPOTIFY: Spotify = { configured: true, linked: true, account: "Stargazer", error: "", playing: null };
const TRACK = { title: "Slow Orbit", artist: "Paper Moons", album: "Tides", is_playing: true };

const fetchedAt = (at: string) => ({ current: {}, fetched_at: at }) as unknown as Weather;

type Changes = Partial<Omit<HomeFacts, "display" | "settings">> & {
  display?: Partial<DisplayStatus>;
  place?: Place | null;
  isTwentyFourHour?: boolean;
  entries?: Settings["schedule"]["entries"];
  view?: Settings["planets"]["view"];
};

/** The sentence as text, with what can be tapped in brackets and the sheet it opens. */
const say = ({ display, place = HOBART, isTwentyFourHour = false, entries = [], view, ...facts }: Changes): string => {
  const settings = {
    planets: { view },
    clock: { twenty_four_hour: isTwentyFourHour },
    weather: { place, units: "celsius" },
    schedule: { enabled: true, entries },
  } as unknown as Settings;
  const parts = describeHome({
    display: { ...DISPLAY, ...display },
    // 23:15 at the display, whatever the time is at the phone
    now: "2026-12-22T23:15:00+11:00",
    settings,
    isOn: true,
    albumNames: ["Summer"],
    emptyAlbumNames: [],
    spotify: undefined,
    weather: undefined,
    ...facts,
  });
  return parts
    .map((part) => (typeof part === "string" ? part : `[${part.text}](${part.sheet})`))
    .join("")
    .replaceAll("\u00a0", " ");
};

const OFF_AT_NIGHT = { until: "2026-12-23T22:30:00+11:00", then: "off" } as const;
const OFF_SOON = { until: "2026-12-23T04:35:00+11:00", then: "off" } as const;
const PHOTOS_AT_SEVEN = { until: "2026-12-23T07:00:00+11:00", then: "photos" } as const;
const PHOTOS = { showing: "photos", photo: { id: "a", album_id: "b", album_name: "Garden" } } as const;
const MUSIC = { showing: "now-playing", because: "music" } as const;

test.each<[Changes, string]>([
  // Each layout, and what the schedule does next
  [{}, "Showing the [planets](planets)."],
  [{ view: "planets" }, "Showing the [planets](planets)."],
  [{ view: "galaxy" }, "Showing the [galaxy](planets)."],
  [{ view: "galaxy", display: PHOTOS_AT_SEVEN }, "Showing the [galaxy](planets) until [7 am](schedule)."],
  [{ display: OFF_AT_NIGHT }, "Showing the [planets](planets). Off at [10:30 pm tomorrow](schedule)."],
  [{ display: OFF_SOON }, "Showing the [planets](planets). Off at [4:35 am](schedule)."],
  [{ display: PHOTOS_AT_SEVEN }, "Showing the [planets](planets) until [7 am](schedule)."],
  [{ display: PHOTOS_AT_SEVEN, isTwentyFourHour: true }, "Showing the [planets](planets) until [07:00](schedule)."],
  [{ display: { showing: "weather" } }, "Showing the weather in [Hobart](place)."],
  [{ display: { showing: "weather" }, place: null }, "Choose a [place](place) to see its weather here."],
  [{ display: { showing: "weather" }, weather: fetchedAt("2026-12-22T12:00:00+11:00") }, "Showing the weather in [Hobart](place)."],
  // Twelve hours is as long as the display shows a forecast
  [
    { display: { showing: "weather" }, weather: fetchedAt("2026-12-22T11:00:00+11:00") },
    "There is no weather for [Hobart](place) right now.",
  ],
  [
    { display: { showing: "weather" }, weather: { current: null, fetched_at: null } as Weather },
    "There is no weather for [Hobart](place) right now.",
  ],
  [{ display: { showing: "forest" } }, "Showing the [forest](forest)."],
  [{ display: { showing: "forest", ...PHOTOS_AT_SEVEN } }, "Showing the [forest](forest) until [7 am](schedule)."],
  [{ display: { showing: "garden", ...OFF_AT_NIGHT } }, "Showing the [garden](garden). Off at [10:30 pm tomorrow](schedule)."],
  [{ display: PHOTOS }, "Showing [photos](photo-settings) from [Summer](albums)."],
  [
    { display: { ...PHOTOS, ...OFF_AT_NIGHT }, albumNames: ["Summer", "Garden"] },
    "Showing [photos](photo-settings) from [2 albums](albums). Off at [10:30 pm tomorrow](schedule).",
  ],
  [{ display: PHOTOS, albumNames: undefined }, "Showing [photos](photo-settings)."],
  [
    { display: { ...PHOTOS, between: "planets", ...PHOTOS_AT_SEVEN } },
    "Showing the [planets](planets) between [photos](photo-settings) until [7 am](schedule).",
  ],
  [{ display: { ...PHOTOS, between: "weather" } }, "Showing the [weather](place) between [photos](photo-settings)."],
  // The version before this one, met while the display goes back to it
  [
    { display: { ...PHOTOS, between: undefined as unknown as "" } },
    "Showing [photos](photo-settings) from [Summer](albums).",
  ],
  [{ display: { ...PHOTOS, paused: true } }, "Paused on a photo from [Garden](albums)."],
  [{ display: { ...PHOTOS, paused: true, photo: null } }, "Paused on a [photo](albums)."],
  [
    { display: { because: "no-photos" }, albumNames: [] },
    "Showing the [planets](planets), because no [photos](albums) are chosen.",
  ],
  [
    { view: "galaxy", display: { because: "no-photos" }, albumNames: [] },
    "Showing the [galaxy](planets), because no [photos](albums) are chosen.",
  ],
  [
    { view: "galaxy", display: { ...PHOTOS, between: "planets" } },
    "Showing the [galaxy](planets) between [photos](photo-settings).",
  ],
  [
    { display: { because: "no-photos" }, albumNames: [], emptyAlbumNames: ["Summer"] },
    "Showing the [planets](planets), because [Summer](albums) is empty.",
  ],
  [
    { display: { because: "no-photos" }, albumNames: [], emptyAlbumNames: ["Summer", "Garden"] },
    "Showing the [planets](planets), because the [albums](albums) you chose are empty.",
  ],

  // Music
  [{ display: MUSIC }, "Showing [music](spotify)."],
  [
    { display: { ...MUSIC, ...OFF_AT_NIGHT }, spotify: { ...SPOTIFY, playing: TRACK } },
    "Playing Slow Orbit by Paper Moons, from [Spotify](spotify). Off at [10:30 pm tomorrow](schedule).",
  ],
  [
    { display: MUSIC, spotify: { ...SPOTIFY, playing: { ...TRACK, is_playing: false } } },
    "Paused on Slow Orbit by Paper Moons, from [Spotify](spotify).",
  ],
  [
    { display: MUSIC, spotify: { ...SPOTIFY, playing: { ...TRACK, title: "A".repeat(80), artist: "" } } },
    `Playing ${"A".repeat(31)}…, from [Spotify](spotify).`,
  ],
  [{ display: MUSIC, spotify: SPOTIFY }, "Waiting for [Spotify](spotify) to play something."],
  [{ display: MUSIC, spotify: { ...SPOTIFY, linked: false } }, "Music needs [Spotify](spotify), which isn't linked yet."],
  [
    { display: MUSIC, spotify: { ...SPOTIFY, configured: false, linked: false } },
    "Music needs [Spotify](spotify), which isn't set up.",
  ],

  // Off, by hand and by the schedule, and on although it is meant to be off
  [{ display: { showing: "off", because: "power" }, isOn: false }, "The display is off."],
  [{ display: OFF_AT_NIGHT, isOn: false }, "The display is off."],
  [
    { display: { showing: "off", because: "schedule", ...PHOTOS_AT_SEVEN }, isOn: false },
    "The display is off until [7 am](schedule).",
  ],
  [
    { display: { showing: "off", because: "schedule", until: "2026-12-23T16:35:00+11:00", then: "photos" }, isOn: false },
    "The display is off until [4:35 pm tomorrow](schedule).",
  ],
  [
    { display: { by_hand: true }, entries: [{ from: "22:30", to: "07:00", show: "off", brightness: 60 }] },
    "Showing the [planets](planets), though it's meant to be off until [7 am](schedule).",
  ],
  [
    {
      display: { by_hand: true, until: "2026-12-23T00:30:00+11:00", then: "weather" },
      entries: [{ from: "20:00", to: "00:30", show: "photos", brightness: 60 }],
    },
    "Showing the [planets](planets) until [12:30 am](schedule).",
  ],

  // Everything that stands in front of the layouts
  [
    { display: { showing: "off", because: "heat" }, isOn: false },
    "The display got too warm and switched itself off. It comes back when it has cooled.",
  ],
  [{ display: { showing: "special", because: "special", piece: "birthday" } }, "Playing the birthday surprise."],
  [{ display: { showing: "special", because: "special", piece: "valentines" } }, "Playing the Valentine's Day surprise."],
  [
    { display: { showing: "weather", because: "forecast", ...PHOTOS_AT_SEVEN } },
    "Showing the forecast that somebody is looking through. It goes away by itself.",
  ],
  [{ display: { showing: "weather", because: "forecast" }, isOn: false }, "The display is off."],
  [{ display: { showing: "test", because: "test" } }, "Showing a [test pattern](device)."],
  [{ display: { showing: "setup", because: "setup" } }, "Showing the QR code that opens this page. It goes away by itself."],
])("%j is said", (facts, sentence) => {
  expect(say(facts)).toBe(sentence);
});

test.each<[Partial<DisplayStatus>, DisplayStatus["layout"]]>([
  [{ showing: "weather", because: "schedule" }, "weather"],
  [{ showing: "now-playing", because: "music" }, "now-playing"],
  [{ showing: "planets", because: "no-photos" }, "photos"],
  [{ showing: "weather", because: "forecast", layout: "photos" }, "photos"],
  [{ showing: "off", because: "power", layout: "photos" }, "photos"],
])("the layout whose turn it is in %j", (display, layout) => {
  expect(findLayout({ ...DISPLAY, ...display })).toBe(layout);
});
