import { useState } from "react";
import type { CSSProperties } from "react";

import LandingIcon from "../components/LandingIcon";
import Button from "../components/Button";
import Screen from "../components/Screen";
import Group from "../components/Group";
import Input from "../components/Input";

import LockIconDark from "../assets/lock-icon-dark.png";
import LockIconLight from "../assets/lock-icon-light.png";

import useTheme, { type ColorScheme } from "../hooks/useTheme";

type PinRejection = "wrong-pin" | "locked-out";

const PIN_REJECTION_NOTES: Record<PinRejection, string> = {
  "wrong-pin": "That PIN isn't right. Try again.",
  "locked-out": "Too many wrong PINs. Wait a minute, then try again.",
};

interface PinSubmission {
  pin: string;
  setPinRejection: (pinRejection: PinRejection) => void;
}

/**
 * Sends the PIN to the Pi, then opens what it was guarding or says why it was turned down
 */
const onPinSubmit = async ({ pin, setPinRejection }: PinSubmission) => {
  const response = await fetch("/api/unlock", {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ pin }),
  });

  if (response.status === 401) return setPinRejection("wrong-pin");
  if (response.status === 429) return setPinRejection("locked-out");
  if (!response.ok) throw new Error(`Request failed: ${response.status}`);

  // The Pi now remembers this phone, so loading the page again goes past the PIN
  window.location.reload();
};

/**
 * Asks for the settings PIN chosen during setup.
 */
const EnterPin = () => {
  const [pin, setPin] = useState("");
  const [pinRejection, setPinRejection] = useState<PinRejection | null>(null);
  const { colors, isDarkMode } = useTheme();
  const styles = createStyles(colors);

  return (
    <Screen
      footer={
        <Button
          text="Unlock"
          disabled={pin.length !== 4}
          action={() => onPinSubmit({ pin, setPinRejection })}
        />
      }
    >
      <LandingIcon src={isDarkMode ? LockIconDark : LockIconLight} alt="A padlock" size={125} />
      <h1 style={styles.heading}>Enter your PIN</h1>
      <p style={styles.blurb}>Settings are protected by the PIN you chose during setup.</p>

      <Group title="PIN">
        <Input type="pin" value={pin} setValue={setPin} placeholder="4 digits" />
      </Group>

      {pinRejection && <p style={styles.rejection}>{PIN_REJECTION_NOTES[pinRejection]}</p>}
    </Screen>
  );
};

const createStyles = (colors: ColorScheme) =>
  ({
    heading: { textAlign: "center" },
    blurb: { color: colors.textMuted, fontWeight: 450, textAlign: "center" },
    rejection: { color: colors.danger, textAlign: "center" },
  }) satisfies Record<string, CSSProperties>;

export default EnterPin;
