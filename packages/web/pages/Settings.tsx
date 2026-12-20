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

type DeviceDetailsState = DeviceDetails | "loading" | "unavailable";

type SoftwareUpdateStatus =
  | "checking"
  | "unknown"
  | "up-to-date"
  | "available"
  | "installing"
  | "installed"
  | "install-failed";

const SOFTWARE_UPDATE_NOTES: Record<SoftwareUpdateStatus, string> = {
  checking: "Checking for an update...",
  unknown: "Couldn't check for an update.",
  "up-to-date": "The display is up to date.",
  available: "A new version is ready to install.",
  installing:
    "Installing. A blue light circles in the corner of the display while the new version downloads, " +
    "which takes a few minutes. The display then restarts by itself.",
  installed: "The display has been updated.",
  "install-failed": "The update couldn't be installed. Try again in a minute.",
};

type DeviceResetState = "not-reset" | "resetting" | "reset" | "failed";

const DEVICE_RESET_NOTES: Record<Exclude<DeviceResetState, "reset">, string> = {
  "not-reset": "Forgets your home Wi-Fi, Spotify and PIN, and starts setup again.",
  resetting: "Resetting...",
  failed: "Couldn't reset the display. Try again.",
};

const SOFTWARE_UPDATE_POLL_MS = 5_000;
const LOCKED_STATUS = 401;

/**
 * Asks the Pi what the settings page shows about it
 */
const fetchDeviceDetails = async (): Promise<DeviceDetails> => {
  const response = await fetch("/api/device-details");

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  return response.json();
};

/**
 * Returns what the settings page says about an update, from what the Pi says about one
 */
const toSoftwareUpdateStatus = ({ isAvailable, installState }: SoftwareUpdate): SoftwareUpdateStatus => {
  if (installState === "installing") return "installing";
  if (installState === "failed") return "install-failed";
  if (isAvailable) return "available";

  return installState === "installed" ? "installed" : "up-to-date";
};

/**
 * Asks the Pi whether a newer version has been published, and how installing one is going
 */
const fetchSoftwareUpdateStatus = async (): Promise<SoftwareUpdateStatus> => {
  const response = await fetch("/api/software-update");

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  return toSoftwareUpdateStatus(await response.json());
};

/**
 * Asks the Pi how the install is going, for as long as it is under way
 */
const followSoftwareUpdate = async (setSoftwareUpdateStatus: (status: SoftwareUpdateStatus) => void) => {
  const response = await fetch("/api/software-update").catch(() => null);

  // The display restarts into the new version, and forgets which phones have entered its PIN when it
  // does. Being locked out is the new version answering, so the page starts again from the PIN
  if (response?.status === LOCKED_STATUS) return window.location.reload();

  // No answer is the display part way through restarting
  if (response?.ok) setSoftwareUpdateStatus(toSoftwareUpdateStatus(await response.json()));
};

/**
 * Has the Pi install the new version, and says so if the Pi couldn't start
 */
const onSoftwareUpdate = async (setSoftwareUpdateStatus: (status: SoftwareUpdateStatus) => void) => {
  // The tap is answered here straight away, as the Pi can take a few seconds to
  setSoftwareUpdateStatus("installing");

  const response = await fetch("/api/software-update", { method: "POST" }).catch(() => null);

  if (!response?.ok) setSoftwareUpdateStatus("install-failed");
};

/**
 * Has the Pi forget its Spotify login, settings PIN and home Wi-Fi, once the user has confirmed
 */
const onDeviceReset = async (setDeviceResetState: (deviceResetState: DeviceResetState) => void) => {
  const isConfirmed = window.confirm(
    "Forget your home Wi-Fi, Spotify and PIN? The display will need setting up again.",
  );
  if (!isConfirmed) return;

  setDeviceResetState("resetting");

  const response = await fetch("/api/factory-reset", { method: "POST" }).catch(() => null);

  setDeviceResetState(response?.ok ? "reset" : "failed");
};

/**
 * Shows what the display is linked to. New features for the display get their controls here.
 */
const Settings = () => {
  const [deviceDetails, setDeviceDetails] = useState<DeviceDetailsState>("loading");
  const [softwareUpdateStatus, setSoftwareUpdateStatus] = useState<SoftwareUpdateStatus>("checking");
  const [deviceResetState, setDeviceResetState] = useState<DeviceResetState>("not-reset");
  const { colors, isDarkMode, setIsDarkMode } = useTheme();
  const styles = createStyles(colors);

  useEffect(() => {
    fetchDeviceDetails()
      .then(setDeviceDetails)
      .catch(() => setDeviceDetails("unavailable"));

    fetchSoftwareUpdateStatus()
      .then(setSoftwareUpdateStatus)
      .catch(() => setSoftwareUpdateStatus("unknown"));
  }, []);

  useEffect(() => {
    if (softwareUpdateStatus !== "installing") return;

    const poll = setInterval(() => followSoftwareUpdate(setSoftwareUpdateStatus), SOFTWARE_UPDATE_POLL_MS);
    return () => clearInterval(poll);
  }, [softwareUpdateStatus]);

  /**
   * Returns what a row about the device shows: the detail itself, or why it isn't there
   */
  const describeDeviceDetail = (readDetail: (deviceDetails: DeviceDetails) => string): string => {
    if (deviceDetails === "loading") return "Loading...";
    if (deviceDetails === "unavailable") return "Couldn't load";

    return readDetail(deviceDetails);
  };

  if (deviceResetState === "reset") {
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
        <Row label="Account" value={describeDeviceDetail((details) => details.spotifyAccountName)} />
        <Row label="Status" value="✓ Linked" isGood />
      </Group>

      <Group title="Device">
        <Row label="Wi-Fi" value={describeDeviceDetail((details) => details.homeWiFiName)} />
        <Row label="Dark mode">
          <Toggle label="Dark mode" isOn={isDarkMode} setIsOn={setIsDarkMode} />
        </Row>
      </Group>

      <Group title="Software" note={SOFTWARE_UPDATE_NOTES[softwareUpdateStatus]}>
        <Row label="Version" value={describeDeviceDetail((details) => `v${details.softwareVersion}`)} />
        {(softwareUpdateStatus === "available" || softwareUpdateStatus === "install-failed") && (
          <Action text="Install update" action={() => onSoftwareUpdate(setSoftwareUpdateStatus)} />
        )}
      </Group>

      <Group note={DEVICE_RESET_NOTES[deviceResetState]}>
        <Action text="Reset device" isDestructive action={() => onDeviceReset(setDeviceResetState)} />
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
