import celestialMelodyDark from "../assets/celestial-melody-icon-dark.png";
import celestialMelodyLight from "../assets/celestial-melody-icon-light.png";
import lockDark from "../assets/lock-icon-dark.png";
import lockLight from "../assets/lock-icon-light.png";
import qrCodeDark from "../assets/qr-code-icon-dark.png";
import qrCodeLight from "../assets/qr-code-icon-light.png";
import settingsDark from "../assets/settings-icon-dark.png";
import settingsLight from "../assets/settings-icon-light.png";
import spotifyDark from "../assets/spotify-icon-dark.png";
import spotifyLight from "../assets/spotify-icon-light.png";

/** The owner's icons, and the only ones the dashboard has. */
export const ICONS = {
  "celestial-melody": { light: celestialMelodyLight, dark: celestialMelodyDark },
  lock: { light: lockLight, dark: lockDark },
  "qr-code": { light: qrCodeLight, dark: qrCodeDark },
  settings: { light: settingsLight, dark: settingsDark },
  spotify: { light: spotifyLight, dark: spotifyDark },
};

export type IconName = keyof typeof ICONS;
