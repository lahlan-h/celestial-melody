export type Connectivity = "connected" | "disconnected";
export type Status = { connection: Connectivity; isSpotifyLoggedIn: boolean };
export type SoftwareUpdate = { isAvailable: boolean };
