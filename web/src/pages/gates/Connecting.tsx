import Heading from "../../components/Heading";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import Screen from "../../components/Screen";

/** Shown until the display first answers. */
const Connecting = () => (
  <Screen>
    <Page>
      <LandingIcon name="celestial-melody" alt="The Celestial Melody logo" />
      <Heading title="Connecting to the display…" />
    </Page>
  </Screen>
);

export default Connecting;
