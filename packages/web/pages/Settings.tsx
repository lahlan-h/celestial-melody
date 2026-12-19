import { useEffect, useState } from "react";
import type { CSSProperties } from "react";

import Button from "../components/Button";
import Screen from "../components/Screen";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

import type { SoftwareUpdate } from "@celestial-melody/types";

type SoftwareUpdateStatus = "checking" | "unknown" | "up-to-date" | "available" | "installing";

const SOFTWARE_UPDATE_NOTES: Record<SoftwareUpdateStatus, string> = {
  checking: "Checking for an update...",
  unknown: "Couldn't check for an update.",
  "up-to-date": "The display is up to date.",
  available: "A new version is ready to install.",
  installing: "Installing. The display restarts by itself once the new version has downloaded.",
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
 * Has the Pi install the new version, then marks it as installing
 */
const onSoftwareUpdate = async (setSoftwareUpdateStatus: (status: SoftwareUpdateStatus) => void) => {
  const response = await fetch("/api/software-update", { method: "POST" });

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  setSoftwareUpdateStatus("installing");
};

const Settings = () => {
  const [softwareUpdateStatus, setSoftwareUpdateStatus] = useState<SoftwareUpdateStatus>("checking");
  const { colors } = useTheme();
  const styles = createStyles(colors);

  useEffect(() => {
    fetchSoftwareUpdateStatus()
      .then(setSoftwareUpdateStatus)
      .catch(() => setSoftwareUpdateStatus("unknown"));
  }, []);

  return (
    <Screen
      footer={
        <Button
          text="Update"
          disabled={softwareUpdateStatus !== "available"}
          action={() => onSoftwareUpdate(setSoftwareUpdateStatus)}
        />
      }
    >
      <p>You're all set. Play something on Spotify and watch the display!</p>
      <p style={styles.softwareUpdateNote}>{SOFTWARE_UPDATE_NOTES[softwareUpdateStatus]}</p>
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    softwareUpdateNote: { color: colors.textMuted },
  }) satisfies Record<string, CSSProperties>;

export default Settings;
