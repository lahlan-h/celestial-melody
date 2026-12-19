export type Connectivity = "connected" | "disconnected";
export type Status = { connection: Connectivity; isSpotifyLoggedIn: boolean; isUnlocked: boolean };
export type DeviceDetails = { spotifyAccountName: string; homeWiFiName: string; softwareVersion: string };
export type SoftwareUpdate = { isAvailable: boolean };
