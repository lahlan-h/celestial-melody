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

export type Layout = "photos" | "photos-info" | "clock-weather" | "now-playing";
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
  | "test";

export interface DisplayStatus {
  showing: Showing;
  because: Because;
  /** The chosen layout, whatever is showing instead of it. */
  layout: Layout;
  paused: boolean;
  photo: { id: string; album_id: string; album_name: string } | null;
  /** The piece for a special day that is playing, or empty. */
  piece: Piece | "";
  brightness: number;
  /** A test pattern's name, or empty. */
  scene: string;
  scenes: string[];
}

export type SlideshowAction = "pause" | "resume" | "next" | "previous";

/** In the order an install goes through them. */
export type UpdatePhase =
  | "idle"
  | "checking"
  | "downloading"
  | "verifying"
  | "testing"
  | "switching"
  | "confirming";

export interface UpdaterStatus {
  version: string;
  running: { id: string; slot: string } | null;
  current: string;
  previous: string;
  pending: string;
  data_usable: boolean;
  phase: UpdatePhase;
  available: { id: string; version: string } | null;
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

export interface Status {
  version: string;
  uptime_seconds: number;
  ready: boolean;
  network: {
    online: boolean;
    address: string;
    wifi: { ssid: string; signal_dbm: number } | null;
  };
  time: { now: string; zone: string; synced: boolean };
  storage: {
    directory: string;
    /** Nothing can be kept. */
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
}

export interface Settings {
  brightness: number;
  layout: Layout;
  /** The on/off switch. "off" goes back to "on" at the schedule's next change. */
  power: "on" | "off";
  photos: {
    overlay: "none" | "clock" | "clock-weather";
    interval_seconds: number;
    order: "ordered" | "shuffled";
    transition: "crossfade" | "fade" | "cut";
    info_every: number;
  };
  clock: { twenty_four_hour: boolean };
  weather: { place: Place | null; units: "celsius" | "fahrenheit" };
  music: { takes_over: boolean };
  schedule: { enabled: boolean; entries: ScheduleEntry[] };
  /** The dates are "YYYY-MM-DD", or null while none is set. */
  special_days: { birthday: string | null; anniversary: string | null; valentines: boolean; new_year: boolean };
  test_pattern: string;
}

/** Any part of the settings: groups are merged, the schedule's entries and the place are replaced whole. */
export type SettingsPatch = {
  [Key in keyof Settings]?: Settings[Key] extends object ? Partial<Settings[Key]> : Settings[Key];
};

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
  wind_direction: number;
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
  temperature_unit: string;
  wind_unit: string;
  fetched_at: string | null;
  stale: boolean;
  /** Why the last refresh failed, or empty. What was last known is still served. */
  error: string;
  current: CurrentWeather | null;
  hourly: HourlyWeather[];
  daily: DailyWeather[];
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
}
