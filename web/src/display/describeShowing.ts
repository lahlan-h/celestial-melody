import type { DisplayStatus, ScheduleEntry, Settings, Spotify, Status } from "../api/types";
import { formatTime, readTime } from "./format";
import { LAYOUT_NAMES, PIECE_NAMES } from "./options";

export interface ShowingDescription {
  /** What the panel shows, such as "Photos · Summer". */
  title: string;
  /** Why, as a sentence. */
  reason: string;
}

const isWithin = (time: string, { from, to }: ScheduleEntry): boolean =>
  // An entry whose end is not after its start crosses midnight
  from < to ? from <= time && time < to : time >= from || time < to;

/** The schedule's entry that is in force, as the display picks it: the first one that covers the time. */
export const findScheduleEntry = (entries: readonly ScheduleEntry[], time: string): ScheduleEntry | undefined =>
  entries.find((entry) => isWithin(time, entry));

const describeWhat = (display: DisplayStatus, playing: Spotify["playing"] | undefined): string => {
  switch (display.showing) {
    case "photos":
    case "photos-info": {
      const name = LAYOUT_NAMES[display.showing];
      return display.photo ? `${name} · ${display.photo.album_name}` : name;
    }
    case "clock-weather":
      return LAYOUT_NAMES[display.showing];
    case "now-playing":
      return playing ? `${playing.title} · ${playing.artist}` : LAYOUT_NAMES[display.showing];
    case "off":
      return "Off";
    case "special":
      return display.piece ? PIECE_NAMES[display.piece] : "A special day";
    case "setup":
      return "A QR code for this page";
    case "test":
      return `Test pattern · ${display.scene}`;
  }
};

/** Says what the panel is showing and why. Settings and playing may not be known yet. */
export const describeShowing = (
  { display, time }: Pick<Status, "display" | "time">,
  settings: Settings | undefined,
  playing: Spotify["playing"] | undefined,
): ShowingDescription => {
  const title = describeWhat(display, playing);
  const isOff = display.showing === "off";
  const chosen = LAYOUT_NAMES[display.layout];

  switch (display.because) {
    case "chosen":
      if (display.showing === "now-playing" && !playing) {
        return { title, reason: "Nothing is playing, so the display rests on its logo." };
      }
      return { title, reason: display.paused ? "The slideshow is paused." : "The layout you chose." };
    case "schedule": {
      const entry = findScheduleEntry(settings?.schedule.entries ?? [], readTime(time.now));
      const until = entry && formatTime(entry.to, settings?.clock.twenty_four_hour ?? false);
      if (isOff) return { title: until ? `Off until ${until}` : "Off", reason: "The schedule switched it off." };
      return { title, reason: until ? `On the schedule until ${until}.` : "On the schedule." };
    }
    case "music":
      return { title, reason: `Now playing because music started. ${chosen} comes back when it stops.` };
    case "no-photos":
      return { title, reason: `${chosen} needs a photo in rotation, and there is none yet.` };
    case "special":
      return { title, reason: `A piece for a special day. ${chosen} comes back when it is over.` };
    case "power":
      return {
        title,
        reason: settings?.schedule.enabled && settings.schedule.entries.length > 0
          ? "It was switched off by hand, until the schedule's next change."
          : "It was switched off by hand.",
      };
    case "heat":
      return { title: "Off to cool down", reason: "The display got too warm. It comes back on by itself." };
    case "setup":
      return { title, reason: "It goes away once this page has been opened." };
    case "test":
      return { title, reason: "It is there to check the panel, and covers everything else until it is stopped." };
  }
};
