import type { CSSProperties } from "react";

import LandingIcon from "../components/LandingIcon";
import Button from "../components/Button";
import Screen from "../components/Screen";
import Group from "../components/Group";
import Row from "../components/Row";

import SpotifyIconDark from "../assets/spotify-icon-dark.png";
import SpotifyIconLight from "../assets/spotify-icon-light.png";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

// Where the Pi sends the phone back to when a login at Spotify didn't work out (see /api/spotify/callback)
const isLoginFailed = new URLSearchParams(window.location.search).get("spotify-login") === "failed";

/**
 * Sends the user to Spotify to let the display see what they're listening to.
 */
const LinkSpotify = () => {
  const { colors, isDarkMode } = useTheme();
  const styles = createStyles(colors);

  return (
    <Screen
      footer={<Button text="Link Spotify" action={() => window.location.assign("/api/spotify/login")} />}
    >
      <LandingIcon src={isDarkMode ? SpotifyIconDark : SpotifyIconLight} alt="The Spotify Logo" size={125} />
      <h1 style={styles.heading}>Link Spotify</h1>
      <p style={styles.blurb}>
        Connect your Spotify account so the display can show what you're listening to.
      </p>

      <Group title="Progress" note="You'll sign in on Spotify's site, then come straight back here.">
        <Row label="Wi-Fi" value="✓ Connected" isGood />
        <Row label="Spotify" value="Not linked" />
      </Group>

      {isLoginFailed && <p style={styles.rejection}>Spotify wasn't linked. Try again.</p>}
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    blurb: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
    rejection: { color: colors.danger, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default LinkSpotify;
