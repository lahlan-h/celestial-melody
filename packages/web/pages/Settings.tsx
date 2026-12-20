import { useEffect, useState } from "react";
import type { CSSProperties } from "react";

import LandingIcon from "../components/LandingIcon";
import Screen from "../components/Screen";
import Group from "../components/Group";
import Row from "../components/Row";
import Toggle from "../components/Toggle";
import Action from "../components/Action";

import SettingsIconDark from "../assets/settings-icon-dark.png";
import SettingsIconLight from "../assets/settings-icon-light.png";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

import type { DeviceDetails, SoftwareUpdate } from "@celestial-melody/types";

type SoftwareUpdateStatus =
  | "checking"
  | "unknown"
  | "up-to-date"
  | "available"
  | "installing"
  | "install-failed";

const SOFTWARE_UPDATE_NOTES: Record<SoftwareUpdateStatus, string> = {
  checking: "Checking for an update...",
  unknown: "Couldn't check for an update.",
  "up-to-date": "The display is up to date.",
  available: "A new version is ready to install.",
  installing:
    "Installing. The new version takes a few minutes to download, then the display restarts by itself.",
  "install-failed": "Couldn't start the update. Try again in a minute.",
};

/**
 * Asks the Pi what the settings page shows about it
 */
const fetchDeviceDetails = async (): Promise<DeviceDetails> => {
  const response = await fetch("/api/device-details");

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  return response.json();
};

/**
 * Asks the Pi whether a newer version has been published
 */
const fetchSoftwareUpdateStatus = async (): Promise<SoftwareUpdateStatus> => {
  const response = await fetch("/api/software-update");

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  const softwareUpdate: SoftwareUpdate = await response.json();
  return softwareUpdate.isAvailable ? "available" : "up-to-date";
};

/**
 * Has the Pi install the new version, and says so if the Pi couldn't start
 */
const onSoftwareUpdate = async (setSoftwareUpdateStatus: (status: SoftwareUpdateStatus) => void) => {
  // Nothing on the display changes while the new version downloads, so the tap is answered here straight away
  setSoftwareUpdateStatus("installing");

  const response = await fetch("/api/software-update", { method: "POST" }).catch(() => null);

  if (!response?.ok) setSoftwareUpdateStatus("install-failed");
};

/**
 * Has the Pi forget its Spotify login, settings PIN and home Wi-Fi, once the user has confirmed
 */
const onDeviceReset = async (setIsDeviceReset: (isDeviceReset: boolean) => void) => {
  const isConfirmed = window.confirm(
    "Forget your home Wi-Fi, Spotify and PIN? The display will need setting up again.",
  );
  if (!isConfirmed) return;

  const response = await fetch("/api/factory-reset", { method: "POST" });

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  setIsDeviceReset(true);
};

/**
 * Shows what the display is linked to. New features for the display get their controls here.
 */
const Settings = () => {
  const [deviceDetails, setDeviceDetails] = useState<DeviceDetails | null>(null);
  const [softwareUpdateStatus, setSoftwareUpdateStatus] = useState<SoftwareUpdateStatus>("checking");
  const [isDeviceReset, setIsDeviceReset] = useState(false);
  const { colors, isDarkMode, setIsDarkMode } = useTheme();
  const styles = createStyles(colors);

  useEffect(() => {
    fetchDeviceDetails().then(setDeviceDetails);

    fetchSoftwareUpdateStatus()
      .then(setSoftwareUpdateStatus)
      .catch(() => setSoftwareUpdateStatus("unknown"));
  }, []);

  if (isDeviceReset) {
    return (
      <Screen>
        <h1 style={styles.heading}>The display has been reset</h1>
        <p style={styles.blurb}>Scan the QR code on it to set it up again.</p>
      </Screen>
    );
  }

  return (
    <Screen>
      <LandingIcon src={isDarkMode ? SettingsIconDark : SettingsIconLight} alt="A cog" size={125} />
      <h1 style={styles.heading}>Settings</h1>

      <Group title="Spotify">
        <Row label="Account" value={deviceDetails?.spotifyAccountName} />
        <Row label="Status" value="✓ Linked" isGood />
      </Group>

      <Group title="Device">
        <Row label="Wi-Fi" value={deviceDetails?.homeWiFiName} />
        <Row label="Dark mode">
          <Toggle label="Dark mode" isOn={isDarkMode} setIsOn={setIsDarkMode} />
        </Row>
      </Group>

      <Group title="Software" note={SOFTWARE_UPDATE_NOTES[softwareUpdateStatus]}>
        <Row label="Version" value={deviceDetails ? `v${deviceDetails.softwareVersion}` : undefined} />
        {(softwareUpdateStatus === "available" || softwareUpdateStatus === "install-failed") && (
          <Action text="Install update" action={() => onSoftwareUpdate(setSoftwareUpdateStatus)} />
        )}
      </Group>

      <Group note="Forgets your home Wi-Fi, Spotify and PIN, and starts setup again.">
        <Action text="Reset device" isDestructive action={() => onDeviceReset(setIsDeviceReset)} />
      </Group>
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    blurb: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default Settings;
