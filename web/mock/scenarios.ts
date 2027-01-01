/** What makes one simulated display different from the ordinary one, which has everything set up. */
export interface Scenario {
  description: string;
  setup?: "needed";
  isLocked?: boolean;
  isUnreachable?: boolean;
  /** How long every answer takes. */
  latencyMs?: number;
  /** Every change is answered with this. */
  refusal?: string;
  /** Nobody has configured anything: the contract's defaults. */
  isFresh?: boolean;
  /** Every list is empty, though everything is set up. */
  isEmpty?: boolean;
  isStorageFull?: boolean;
  isReadOnly?: boolean;
  /** It started without its memory card: it takes every change, and keeps none when it is unplugged. */
  isForgetful?: boolean;
  isOffline?: boolean;
  isMusicOn?: boolean;
  /** The device was given no Spotify client id and secret. */
  isSpotifyMissing?: boolean;
  isTestPatternOn?: boolean;
  /** Pretends it is this time of day at the display. */
  clock?: string;
  temperatureCelsius?: number;
  update?: "available" | "installing" | "failed";
}

export const SCENARIOS: Record<string, Scenario> = {
  everything: { description: "Set up, with photos, weather and Spotify" },
  fresh: { description: "Set up a minute ago: the defaults, no photos, no place, no Spotify, no PIN", isFresh: true },
  setup: { description: "On its hotspot, waiting for Wi-Fi details (the password 'wrong' fails)", setup: "needed" },
  locked: { description: "Asks for the PIN, which is 1234", isLocked: true },
  unreachable: { description: "Does not answer", isUnreachable: true },
  slow: { description: "Every answer takes three seconds", latencyMs: 3_000 },
  failing: {
    description: "Answers questions but refuses every change",
    refusal: "The display couldn't save that. Try again in a minute.",
  },
  empty: { description: "Set up, but every list is empty", isEmpty: true },
  full: { description: "Less than 200 MB free, so no photo can be added", isStorageFull: true },
  readonly: { description: "The memory card cannot be written to", isReadOnly: true },
  forgetful: {
    description: "Started without its memory card, so it forgets every change when it is unplugged",
    isFresh: true,
    isForgetful: true,
  },
  offline: { description: "No internet: old weather, no music and no search for books", isOffline: true },
  music: { description: "Music is playing and has taken over", isMusicOn: true },
  "no-spotify": { description: "Built without Spotify's client id and secret", isSpotifyMissing: true },
  off: { description: "22:45, and the schedule has switched it off until 07:00", clock: "22:45" },
  hot: { description: "Too warm, so it has switched itself off", temperatureCelsius: 83 },
  pattern: { description: "A test pattern has been left on", isTestPatternOn: true },
  update: { description: "An update is available; installing it takes about 25 seconds", update: "available" },
  installing: { description: "An update has just begun to install", update: "installing" },
  "update-failed": { description: "The last update could not be installed", update: "failed" },
};

export const DEFAULT_SCENARIO = "everything";
