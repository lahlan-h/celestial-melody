import type { CSSProperties } from "react";

import LandingIcon from "../components/LandingIcon";
import Button from "../components/Button";
import Screen from "../components/Screen";

import SpotifyIconDark from "../assets/spotify-icon-dark.png";
import SpotifyIconLight from "../assets/spotify-icon-light.png";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

/**
 * Sends the user to Spotify to let the display see what they're listening to.
 */
const SpotifyLogin = () => {
  const { colors, isDarkMode } = useTheme();
  const styles = createStyles(colors);

  return (
    <Screen
      footer={
        <Button text="Log in with Spotify" action={() => window.location.assign("/api/spotify/login")} />
      }
    >
      <LandingIcon src={isDarkMode ? SpotifyIconDark : SpotifyIconLight} alt="The Spotify Logo" size={125} />
      <h1 style={styles.heading}>Connect your Spotify</h1>
      <p style={styles.blurb}>Log in so the display can spin the record you're listening to.</p>
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    blurb: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default SpotifyLogin;
