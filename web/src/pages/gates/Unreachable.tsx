import Button from "../../components/Button";
import Heading from "../../components/Heading";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import Screen from "../../components/Screen";

interface UnreachableProps {
  /** The display was seen to begin an update or a restart, so its silence is expected. */
  isRestarting: boolean;
  isChecking: boolean;
  retry: () => void;
}

/** Shown while the display does not answer. App keeps asking, and shows the page again when it does. */
const Unreachable = ({ isRestarting, isChecking, retry }: UnreachableProps) => (
  <Screen
    footer={!isRestarting && <Button text="Try again" busyText="Trying…" isBusy={isChecking} action={retry} />}
  >
    <Page>
      <LandingIcon name="celestial-melody" alt="The Celestial Melody logo" />
      {isRestarting ? (
        <Heading
          title="The display is restarting"
          blurb="This takes a minute or two. Keep it switched on; this page comes back by itself."
        />
      ) : (
        <Heading
          title="Couldn't reach the display"
          blurb="Check the display is switched on and your phone is on the same Wi‑Fi. This page keeps trying by itself."
        />
      )}
    </Page>
  </Screen>
);

export default Unreachable;
