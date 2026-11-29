import { useState } from "react";
import type { CSSProperties } from "react";

import Button from "../components/Button";
import Group from "../components/Group";
import Input from "../components/Input";
import LandingIcon from "../components/LandingIcon";
import Screen from "../components/Screen";

import CelestialMelodyIconDark from "../assets/celestial-melody-icon-dark.png";
import CelestialMelodyIconLight from "../assets/celestial-melody-icon-light.png";
import QRCodeIconDark from "../assets/qr-code-icon-dark.png";
import QRCodeIconLight from "../assets/qr-code-icon-light.png";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

interface WiFiSubmission {
  ssid: string;
  password: string;
  pin: string;
  setSubmitted: (submitted: boolean) => void;
}

const onWiFiSubmit = ({ ssid, password, pin, setSubmitted }: WiFiSubmission) => {
  setSubmitted(true);
};

/**
 * Collects the home Wi-Fi details and a settings PIN, then points the user at the display.
 */
const Setup = () => {
  const [submitted, setSubmitted] = useState(false);
  const [ssid, setSsid] = useState("");
  const [password, setPassword] = useState("");
  const [pin, setPin] = useState("");
  const { colors, isDarkMode } = useTheme();
  const styles = createStyles(colors);

  const canSubmit = ssid !== "" && password !== "" && pin !== "";

  if (submitted)
    return (
      <Screen>
        <LandingIcon src={isDarkMode ? QRCodeIconDark : QRCodeIconLight} alt="QR code" size={125} />
        <h1>Now watch the display</h1>
      </Screen>
    );

  return (
    <Screen
      footer={<Button text="Connect" action={() => onWiFiSubmit({ ssid, password, pin, setSubmitted })} />}
    >
      <LandingIcon
        src={isDarkMode ? CelestialMelodyIconDark : CelestialMelodyIconLight}
        alt="The Celestial Melody Logo"
        size={125}
      />
      <h1 style={styles.heading}>Connect to your Wi-Fi</h1>
      <p style={styles.lead}>Enter your home Wi-Fi details so the display can connect to the internet.</p>

      <Group title="Home Wi-Fi" note="Look for red flashing if details are wrong">
        <Input type="text" label="Network" value={ssid} setValue={setSsid} placeholder="Wi-Fi name" />
        <Input
          type="password"
          label="Password"
          value={password}
          setValue={setPassword}
          placeholder="Required"
        />
      </Group>

      <Group title="Settings Pin" note="You'll use this pin to open settings later">
        <Input type="pin" label="Pin" value={pin} setValue={setPin} placeholder="4 digits" />
      </Group>
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    lead: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default Setup;
