import type { ComponentType } from "react";

import { useGate } from "../../gateActions";
import type { PageProps } from "../../Shell";
import ClockSettings from "./ClockSettings";
import DeviceSettings from "./DeviceSettings";
import DisplaySettings from "./DisplaySettings";
import Overview from "./Overview";
import PreviewSettings from "./PreviewSettings";
import ScheduleSettings from "./ScheduleSettings";
import SecuritySettings from "./SecuritySettings";
import SoftwareSettings from "./SoftwareSettings";
import SpecialDaysSettings from "./SpecialDaysSettings";
import SpotifySettings from "./SpotifySettings";
import WeatherSettings from "./WeatherSettings";

const SECTIONS = new Map<string | null, ComponentType<PageProps>>([
  ["display", DisplaySettings],
  ["schedule", ScheduleSettings],
  ["special-days", SpecialDaysSettings],
  ["clock", ClockSettings],
  ["weather", WeatherSettings],
  ["spotify", SpotifySettings],
  ["security", SecuritySettings],
  ["software", SoftwareSettings],
  ["device", DeviceSettings],
]);

/** The list of sections, or the one the address names: "#/settings/spotify". */
const Settings = (props: PageProps) => {
  const { session } = useGate();
  if (session.dev && props.detail === "preview") return <PreviewSettings />;

  const Section = SECTIONS.get(props.detail) ?? Overview;
  return <Section {...props} />;
};

export default Settings;
