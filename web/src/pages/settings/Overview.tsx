import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { Settings, Spotify, Status } from "../../api/types";
import { useResource } from "../../api/useResource";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import Row from "../../components/Row";
import Toggle from "../../components/Toggle";
import { formatCount } from "../../display/format";
import { LAYOUT_NAMES } from "../../display/options";
import { useGate } from "../../gateActions";
import { toHref } from "../../router/router";
import { useTheme } from "../../theme/useTheme";
import StorageNotice from "./StorageNotice";
import { readUpdateState } from "./updateState";

const describeSchedule = ({ enabled, entries }: Settings["schedule"]): string => {
  if (!enabled) return "Off";
  return entries.length === 0 ? "On, but empty" : formatCount(entries.length, "entry", "entries");
};

const describeSpotify = ({ configured, linked }: Spotify): string => {
  if (!configured) return "Not set up";
  return linked ? "✓ Linked" : "Not linked";
};

const describeSoftware = (status: Status): string => {
  switch (readUpdateState(status.updater).kind) {
    case "installing":
      return "Installing…";
    case "available":
      return "Update available";
    default:
      return `v${status.version}`;
  }
};

/** Every section, each with what it is set to now. A value that is not known yet is left out. */
const Overview = () => {
  const { data: settings } = useSettings();
  const { data: status } = useStatus();
  const { data: spotify } = useResource<Spotify>("/api/spotify");
  const { session } = useGate();
  const { isDarkMode, setIsDarkMode } = useTheme();
  const link = (section: string) => toHref("settings", section);

  return (
    <Page>
      <LandingIcon name="settings" alt="A cog" />
      <Heading title="Settings" />
      <StorageNotice />

      <Group>
        <Row label="Display" value={settings && LAYOUT_NAMES[settings.layout]} href={link("display")} />
        <Row label="Schedule" value={settings && describeSchedule(settings.schedule)} href={link("schedule")} />
        <Row label="Special days" detail="Birthday, anniversary and two more" href={link("special-days")} />
        <Row
          label="Clock"
          value={settings && (settings.clock.twenty_four_hour ? "24-hour" : "12-hour")}
          href={link("clock")}
        />
        <Row
          label="Weather"
          value={settings && (settings.weather.place?.name ?? "No place chosen")}
          href={link("weather")}
        />
        <Row
          label="Spotify"
          value={spotify && describeSpotify(spotify)}
          isGood={spotify?.linked}
          href={link("spotify")}
        />
      </Group>

      <Group title="Appearance" note="Only this page, on this phone. It follows your phone until you choose here.">
        <Row label="Dark mode">
          <Toggle label="Dark mode" isOn={isDarkMode} setIsOn={setIsDarkMode} />
        </Row>
      </Group>

      <Group>
        <Row label="Security" value={session.pin_set ? "PIN set" : "No PIN"} href={link("security")} />
        <Row label="Software" value={status && describeSoftware(status)} href={link("software")} />
        <Row label="Device" detail="Connection, storage and reset" href={link("device")} />
      </Group>

      {session.dev && (
        <Group note="Only on a computer. The real display has no such page.">
          <Row label="Preview" detail="Stands in for what only the device can do" href={link("preview")} />
        </Group>
      )}
    </Page>
  );
};

export default Overview;
