export type Connectivity = "connected" | "disconnected";
export type Status = { connection: Connectivity; isSpotifyLoggedIn: boolean; isUnlocked: boolean };
export type DeviceDetails = { spotifyAccountName: string; homeWiFiName: string; softwareVersion: string };
export type SoftwareUpdateInstallState = "not-installing" | "installing" | "installed" | "failed";
export type SoftwareUpdate = { isAvailable: boolean; installState: SoftwareUpdateInstallState };
