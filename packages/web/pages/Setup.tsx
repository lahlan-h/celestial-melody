import { useState } from "react";
import type { CSSProperties } from "react";

import LandingIcon from "../components/LandingIcon";
import Button from "../components/Button";
import Screen from "../components/Screen";
import Group from "../components/Group";
import Input from "../components/Input";
import Step from "../components/Step";

import CelestialMelodyIconDark from "../assets/celestial-melody-icon-dark.png";
import CelestialMelodyIconLight from "../assets/celestial-melody-icon-light.png";
import QRCodeIconDark from "../assets/qr-code-icon-dark.png";
import QRCodeIconLight from "../assets/qr-code-icon-light.png";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

type SubmissionState = "not-sent" | "sending" | "sent" | "failed";

interface WiFiSubmission {
  ssid: string;
  password: string;
  pin: string;
  setSubmissionState: (submissionState: SubmissionState) => void;
}

/**
 * Sends the home Wi-Fi details to the Pi, and says whether they got there
 */
const onWiFiSubmit = async ({ ssid, password, pin, setSubmissionState }: WiFiSubmission) => {
  setSubmissionState("sending");

  const response = await fetch("/api/connect", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ ssid, password, pin }),
  }).catch(() => null);

  setSubmissionState(response?.ok ? "sent" : "failed");
};

/**
 * Collects the home Wi-Fi details and a settings PIN, then points the user at the display.
 */
const Setup = () => {
  const [submissionState, setSubmissionState] = useState<SubmissionState>("not-sent");
  const [ssid, setSsid] = useState("");
  const [password, setPassword] = useState("");
  const [pin, setPin] = useState("");
  const { colors, isDarkMode } = useTheme();
  const styles = createStyles(colors);

  const canSubmit = ssid !== "" && password !== "" && /^\d{4}$/.test(pin);

  if (submissionState === "sent")
    return (
      <Screen>
        <LandingIcon src={isDarkMode ? QRCodeIconDark : QRCodeIconLight} alt="QR code" size={125} />
        <h1 style={styles.heading}>Now watch the display</h1>
        <p style={styles.blurb}>
          Your details have been sent. This page stops here, follow the steps below!
        </p>
        <Group
          title="What happens next"
          note="If the display flashes a red dot instead, the Wi-Fi details didn't work. Setup will restart shortly; rejoin the hotspot and try again."
        >
          <Step number={1} text="The setup hotspot switches off." />
          <Step number={2} text="Your phone goes back to your home Wi-Fi." />
          <Step number={3} text="A new qr code appears on the display. Scan it to continue." />
        </Group>
      </Screen>
    );

  return (
    <Screen
      footer={
        <Button
          text={submissionState === "sending" ? "Connecting..." : "Connect"}
          disabled={!canSubmit || submissionState === "sending"}
          action={() => onWiFiSubmit({ ssid, password, pin, setSubmissionState })}
        />
      }
    >
      <LandingIcon
        src={isDarkMode ? CelestialMelodyIconDark : CelestialMelodyIconLight}
        alt="The Celestial Melody Logo"
        size={125}
      />
      <h1 style={styles.heading}>Connect to your Wi-Fi</h1>
      <p style={styles.blurb}>Enter your home Wi-Fi details so the display can connect to the internet.</p>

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

      {submissionState === "failed" && (
        <p style={styles.rejection}>
          Couldn't send your details to the display. Check your phone is still on the setup hotspot, then
          try again.
        </p>
      )}
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    blurb: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
    rejection: { color: colors.danger, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default Setup;
