// The shapes of the app's API, as its routes send them. The mock server is typed against these too.

/** A metric of the device: a real value, or the reason there is none. */
export type Reading<T> = { value: T } | { unavailable: string };

export interface Session {
  version: string;
  dev: boolean;
  /** "needed" while the device is on its own hotspot waiting for Wi-Fi details, "joining" while it tries them. */
  setup: "needed" | "joining" | "done";
  locked: boolean;
  pin_set: boolean;
}

export type Layout = "planets" | "weather" | "forest" | "garden" | "photos" | "now-playing";
/** What the Planets screen has in its middle: the sun and its planets, or the Milky Way from above. */
export type PlanetsView = "planets" | "galaxy";
/** The widgets that count books: how many were read this year, their share of the target, and how many it still takes. */
export type BookWidget = "books-read" | "books-target" | "books-left";
/** What a corner of the Planets screen can hold. */
export type Widget =
  | "none"
  | "date"
  | "temperature"
  | "weather"
  | "high-low"
  | "sunrise"
  | "sunset"
  | "moon"
  | BookWidget;
/** The four corners: top left, top right, bottom left, bottom right. */
export type Corners = readonly [Widget, Widget, Widget, Widget];
/** The corner of the Planets screen that counts the days until Christmas. */
export type CountdownCorner = "none" | "top-left" | "top-right" | "bottom-left" | "bottom-right";
/** Where on the panel the clock of the Forest screen stands. */
export type ClockPosition =
  | "top-left"
  | "top"
  | "top-right"
  | "left"
  | "middle"
  | "right"
  | "bottom-left"
  | "bottom"
  | "bottom-right";
export type ClockSize = "small" | "medium" | "large";
export type ClockColor = "cream" | "white" | "gold" | "ember" | "leaf" | "aqua" | "rose" | "lilac";
/** A piece for a special day. */
export type Piece = "birthday" | "anniversary" | "valentines" | "new-year";
export type Showing = Layout | "off" | "setup" | "test" | "special";
export type Because =
  | "chosen"
  | "schedule"
  | "music"
  | "no-photos"
  | "power"
  | "heat"
  | "special"
  | "setup"
  | "test"
  // The weather of a coming hour or day, while somebody looks through the forecast
  | "forecast";

export interface DisplayStatus {
  showing: Showing;
  because: Because;
  /**
   * When the schedule next changes what is shown, in the display's own zone as time.now is, and what it shows
   * then. Null when no change is coming.
   */
  until: string | null;
  then: Layout | "off" | null;
  /** What was chosen by hand is showing although the schedule asks for something else. */
  by_hand: boolean;
  /** The chosen layout, whatever is showing instead of it. */
  layout: Layout;
  paused: boolean;
  photo: { id: string; album_id: string; album_name: string } | null;
  /** The screen that is taking its turn between two photos, or empty. `showing` is "photos" then. */
  between: "planets" | "weather" | "";
  /** The piece for a special day that is playing, or empty. */
  piece: Piece | "";
  /** The one in force, from the schedule or the settings, before the heat limits it. */
  brightness: number;
  /** From 30 November to 24 December, by the display's own calendar. */
  christmas_countdown_offered: boolean;
  /** A test pattern's name, or empty. */
  scene: string;
  scenes: string[];
}

export type SlideshowAction = "pause" | "resume" | "next" | "previous";

/** In the order an install goes through them. */
export type UpdatePhase =
  | "idle"
  | "checking"
  | "preparing"
  | "downloading"
  | "verifying"
  | "testing"
  | "switching"
  | "confirming"
  // Going back to the version before is a single step
  | "reverting";

export interface UpdaterStatus {
  version: string;
  running: { id: string; slot: string } | null;
  current: string;
  previous: string;
  pending: string;
  data_usable: boolean;
  /** False with `data_usable` false for a card that could not be opened at the start: only that can be erased. */
  data_mounted: boolean;
  phase: UpdatePhase;
  available: {
    id: string;
    version: string;
    /** What it brings, a sentence each. Missing from an updater up to 0.5.1, to which a display can go back. */
    notes?: string[];
  } | null;
  /** Empty when nothing has been checked since the start. */
  checked_at: string;
  last_result: {
    at: string;
    result: "installed" | "rolled_back" | "refused" | "interrupted";
    reason: string;
    from_version: string;
    to_version: string;
  } | null;
  /** Why the last check failed, or empty. */
  error: string;
}

/** What the running version brought, a sentence each. */
export interface ReleaseNotes {
  version: string;
  notes: string[];
}

export interface Status {
  version: string;
  uptime_seconds: number;
  ready: boolean;
  network: {
    /** On the home Wi-Fi. */
    online: boolean;
    /** The internet answers through it too. */
    internet: boolean;
    address: string;
    wifi: { ssid: string; signal_dbm: number } | null;
  };
  time: { now: string; zone: string; synced: boolean };
  storage: {
    directory: string;
    /** Nothing can be kept: a change is refused, or gone when the display is next unplugged. */
    read_only: boolean;
    total_bytes: number;
    free_bytes: number;
    photos_bytes: number;
    photo_count: number;
  };
  display: DisplayStatus;
  thermal: {
    stage: "normal" | "dimming" | "off" | "unknown";
    brightness_cap_percent: number;
    panel_off: boolean;
  };
  device: {
    temperature_celsius: Reading<number>;
    uptime_seconds: Reading<number>;
    memory: Reading<{ total_bytes: number; available_bytes: number }>;
    load: Reading<{ one: number; five: number; fifteen: number }>;
    disk: Reading<{ total_bytes: number; free_bytes: number }>;
    throttle: Reading<Record<string, boolean>>;
    under_voltage: Reading<boolean>;
    wifi: Reading<{ interface: string; signal_dbm: number }>;
  };
  panel: {
    connected: boolean;
    answered_ratio: number;
    lit: boolean;
    simulated: boolean;
    last_disconnect: string;
    /** What the panel says of itself and of its last seconds, for the acceptance scripts. Null of a simulated one. */
    hello: Record<string, number> | null;
    stats: Record<string, number> | null;
  };
  updater: { status: UpdaterStatus | null; error: string };
}

export interface Place {
  name: string;
  region: string;
  country: string;
  latitude: number;
  longitude: number;
  timezone: string;
}

export interface ScheduleEntry {
  /** HH:MM in the display's zone. An entry may cross midnight. */
  from: string;
  to: string;
  show: Layout | "off";
  /** From 1 to 100, while the entry is in force. One that shows "off" has no use for it. */
  brightness: number;
}

export interface Settings {
  brightness: number;
  layout: Layout;
  /** The on/off switch. "off" goes back to "on" at the schedule's next change. */
  power: "on" | "off";
  /** The display's own note of when that was, or null. */
  switched_off_at: string | null;
  planets: {
    view: PlanetsView;
    /** Neither orbits nor trails are drawn round the galaxy. */
    orbits: boolean;
    trails: boolean;
    /** Never a widget that counts books. Those are in book_corners. */
    corners: Corners;
    /** Each stands in place of what the same corner holds otherwise. Only "none" and the widgets that count books. */
    book_corners: Corners;
    /** While it is offered it stands in place of what that corner holds, and otherwise it does nothing. */
    christmas_countdown: CountdownCorner;
  };
  forest: {
    /** One of Forests.backgrounds. */
    background: string;
    /** False for the forest alone. */
    clock_shown: boolean;
    clock_position: ClockPosition;
    clock_size: ClockSize;
    clock_color: ClockColor;
    clock_seconds: boolean;
    clock_date: boolean;
  };
  /** What is written over the garden of the books. */
  garden: {
    clock_shown: boolean;
    /** How many books were finished this year. */
    count_shown: boolean;
  };
  photos: {
    overlay: "none" | "clock" | "clock-weather";
    interval_seconds: number;
    order: "ordered" | "shuffled";
    transition: "crossfade" | "fade" | "cut";
    /** After so many photos Planets and Weather are shown too. 0 for never. */
    info_every: number;
  };
  clock: { twenty_four_hour: boolean };
  weather: { place: Place | null; units: "celsius" | "fahrenheit" };
  music: { takes_over: boolean };
  schedule: { enabled: boolean; entries: ScheduleEntry[] };
  /** The dates are "YYYY-MM-DD", or null while none is set. */
  special_days: {
    birthday: string | null;
    anniversary: string | null;
    valentines: boolean;
    new_year: boolean;
    /** Snow and lights over every screen, all day on 25 December. */
    christmas_decorations: boolean;
    /** Confetti and bunting over every screen, all day on the birthday. */
    birthday_decorations: boolean;
  };
  test_pattern: string;
}

/** Any part of the settings: groups are merged, the schedule's entries and the place are replaced whole. */
export type SettingsPatch = {
  [Key in keyof Settings]?: Settings[Key] extends object ? Partial<Settings[Key]> : Settings[Key];
} & {
  /** `was` is the list that the new one was made from. If the display holds another by now, it answers 409. */
  schedule?: { was?: readonly ScheduleEntry[] };
};

export type BookState = "read" | "reading" | "planned";

export interface Book {
  id: string;
  title: string;
  /** Empty when nobody knows it. */
  author: string;
  /** The year it came out, below zero for one before our era, or null when it is not known. */
  first_published: number | null;
  state: BookState;
  /** "YYYY-MM-DD", of a book that is read. It decides the year that the book counts for. */
  finished_on: string | null;
  added_at: string;
}

/** What the search finds of a book. */
export type FoundBook = Pick<Book, "title" | "author" | "first_published">;

/** The answer of /api/books. */
export interface Books {
  /** This year at the display. While its clock is not set the last year with anything in it, or null for none. */
  year: number | null;
  /** How many books are to be read in that year, or null for no target. */
  target: number | null;
  /** Those finished in that year, the latest first. */
  read: Book[];
  reading: Book[];
  planned: Book[];
  /** The other years, the latest first. */
  years: { year: number; target: number | null; read: number }[];
}

/** The answer of /api/books/years/<year>. */
export interface YearOfBooks {
  year: number;
  target: number | null;
  books: Book[];
}

/** The forests there are, by their names in kebab case, in the order they are offered. */
export interface Forests {
  backgrounds: string[];
}

export interface Album {
  id: string;
  name: string;
  in_rotation: boolean;
  photo_count: number;
  cover_photo_id: string | null;
}

export interface Photo {
  id: string;
  added_at: string;
}

export interface AlbumWithPhotos extends Album {
  photos: Photo[];
}

/** The names in internal/sky. */
export type Condition =
  | "clear"
  | "partly-cloudy"
  | "cloudy"
  | "fog"
  | "drizzle"
  | "rain"
  | "heavy-rain"
  | "sleet"
  | "snow"
  | "thunderstorm";

export interface CurrentWeather {
  condition: Condition;
  is_day: boolean;
  description: string;
  temperature: number;
  feels_like: number;
  humidity: number;
  wind_speed: number;
}

export interface HourlyWeather {
  time: string;
  condition: Condition;
  is_day: boolean;
  temperature: number;
  precipitation_chance: number;
}

export interface DailyWeather {
  date: string;
  condition: Condition;
  high: number;
  low: number;
  precipitation_chance: number;
  /** Null while the sun stays up or down all day. */
  sunrise: string | null;
  sunset: string | null;
}

export interface Weather {
  place: Place | null;
  units: Settings["weather"]["units"];
  wind_unit: string;
  fetched_at: string | null;
  stale: boolean;
  /** Why the last refresh failed, or empty. What was last known is still served. */
  error: string;
  current: CurrentWeather | null;
  hourly: HourlyWeather[];
  daily: DailyWeather[];
}

/** One entry of the forecast to preview on the panel, by its time or date exactly as Weather has it. */
export type ForecastEntry = { hour: string } | { day: string };

/** The days that the owner keeps and that cannot be played, with the display's reason for each. */
export interface SpecialDaysReport {
  refusals: Partial<Record<Piece, string>>;
}

export interface Spotify {
  /** False when the device has no Spotify client id and secret. */
  configured: boolean;
  linked: boolean;
  account: string;
  error: string;
  playing: { title: string; artist: string; album: string; is_playing: boolean } | null;
}

/** The switches of the preview on a computer. The route exists only there. */
export interface DevSwitches {
  music: boolean;
  offline: boolean;
  temperature_c: number;
  clock_synced: boolean;
  storage_full: boolean;
  setup: "needed" | "done";
  update: "none" | "available" | "installing" | "failed";
  /** The time that the display pretends it is, by its own clock: "YYYY-MM-DDTHH:MM", or empty for the real one. */
  now: string;
}
