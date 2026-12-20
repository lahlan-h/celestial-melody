import { useEffect, useState } from "react";
import type { CSSProperties } from "react";

import Button from "../components/Button";
import Screen from "../components/Screen";

import useTheme, { type ColorScheme } from "../hooks/useTheme";
import EnterPin from "../pages/EnterPin";
import LinkSpotify from "../pages/LinkSpotify";
import Settings from "../pages/Settings";
import Setup from "../pages/Setup";

import type { Status } from "@celestial-melody/types";

/**
 * Asks the Pi how far through setup it is
 */
const fetchStatus = async (): Promise<Status> => {
  const response = await fetch("/api/status");

  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  return response.json();
};

const App = () => {
  const [status, setStatus] = useState<Status | "loading" | "unreachable">("loading");
  const { colors } = useTheme();
  const styles = createStyles(colors);

  useEffect(() => {
    fetchStatus()
      .then(setStatus)
      .catch(() => setStatus("unreachable"));
  }, []);

  if (status === "loading") {
    return (
      <Screen>
        <p style={styles.blurb}>Connecting to the display...</p>
      </Screen>
    );
  }

  if (status === "unreachable") {
    return (
      <Screen footer={<Button text="Try again" action={() => window.location.reload()} />}>
        <h1 style={styles.heading}>Couldn't reach the display</h1>
        <p style={styles.blurb}>
          Check the display is switched on and your phone is on the same Wi-Fi, then try again.
        </p>
      </Screen>
    );
  }

  if (status.connection !== "connected") return <Setup />;

  if (!status.isUnlocked) return <EnterPin />;

  return status.isSpotifyLoggedIn ? <Settings /> : <LinkSpotify />;
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    blurb: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default App;
