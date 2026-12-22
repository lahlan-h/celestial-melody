import Heading from "../../components/Heading";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import Screen from "../../components/Screen";

/** Shown once the display has forgotten its Wi-Fi, and with it the way this phone reached it. */
const WasReset = () => (
  <Screen>
    <Page>
      <LandingIcon name="qr-code" alt="QR code" />
      <Heading title="The display has been reset" blurb="Scan the QR code on it to set it up again." />
    </Page>
  </Screen>
);

export default WasReset;
