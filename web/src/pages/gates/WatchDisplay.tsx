import Group from "../../components/Group";
import Heading from "../../components/Heading";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import Screen from "../../components/Screen";
import Step from "../../components/Step";

/** Shown once the home Wi-Fi's details are sent: from here on the display leads. */
const WatchDisplay = () => (
  <Screen>
    <Page>
      <LandingIcon name="qr-code" alt="QR code" />
      <Heading
        title="Now watch the display"
        blurb="Your details have been sent. This page stops here, follow the steps below!"
      />
      <Group
        title="What happens next"
        note="If the display flashes a red dot instead, the Wi-Fi details didn't work. Setup will restart shortly; rejoin the hotspot and try again."
      >
        <Step number={1} text="The setup hotspot switches off." />
        {/* Hyphens that do not break, as the line ends right at them on most phones */}
        <Step number={2} text="Your phone goes back to your home Wi‑Fi." />
        <Step number={3} text="A new QR code appears on the display. Scan it to continue." />
      </Group>
    </Page>
  </Screen>
);

export default WatchDisplay;
