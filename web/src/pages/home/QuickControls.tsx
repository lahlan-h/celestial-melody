import { useState } from "react";

import type { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { Settings, Status } from "../../api/types";
import ChoiceList from "../../components/ChoiceList";
import Group from "../../components/Group";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import Skeleton from "../../components/Skeleton";
import Slider from "../../components/Slider";
import Toggle from "../../components/Toggle";
import { LAYOUT_OPTIONS } from "../../display/options";

interface QuickControlsProps {
  settings: ReturnType<typeof useSettings>;
  /** Undefined until the display has first answered. */
  status: Status | undefined;
}

/** Says why choosing a layout does not change the panel, while something stands in front of it. */
const explainLayout = (status: Status | undefined): string | undefined => {
  switch (status?.display.because) {
    case "music":
      return "Shown again when the music stops.";
    case "schedule":
      return "Shown again when the schedule lets go.";
    case "power":
      return "Shown again when the display is switched on.";
    case "special":
      return "Shown again when the piece for the day is over.";
    case "heat":
      return "Shown again when the display has cooled down.";
    case "test":
      return "Shown again when the test pattern is stopped.";
    default:
      return undefined;
  }
};

const explainBrightness = (status: Status | undefined): string | undefined =>
  status?.thermal.stage === "dimming"
    ? `The display is warm, so it holds itself to ${status.thermal.brightness_cap_percent}% for now.`
    : undefined;

// By then the panel has followed the switch, and the status says so
const PANEL_FOLLOWS_MS = 1_500;

const isOffBySchedule = (status: Status | undefined): boolean =>
  status?.display.showing === "off" && status.display.because === "schedule";

const explainPower = ({ power, schedule }: Settings, status: Status | undefined): string | undefined => {
  if (power === "off") {
    return schedule.enabled && schedule.entries.length > 0
      ? "It comes back on by itself at the schedule's next change."
      : "It stays off until you switch it on.";
  }
  return isOffBySchedule(status)
    ? "The schedule switched it off. Switched on now, it stays on until the schedule's next change."
    : undefined;
};

/** The display's on/off switch. */
const PowerSwitch = ({ settings, status }: { settings: QuickControlsProps["settings"]; status: Status | undefined }) => {
  const { refresh } = useStatus();
  // What was just asked for, until the status can be believed again
  const [asked, setAsked] = useState<boolean | null>(null);
  if (!settings.data) return null;
  const isOn = asked ?? (settings.data.power === "on" && !isOffBySchedule(status));

  const switchTo = async (wanted: boolean) => {
    setAsked(wanted);
    if (await settings.change({ power: wanted ? "on" : "off" })) {
      await new Promise((resolve) => setTimeout(resolve, PANEL_FOLLOWS_MS));
      await refresh();
    } else {
      // A display whose storage has failed switches on all the same
      await settings.refresh();
    }
    setAsked(null);
  };

  return (
    <Group note={explainPower(settings.data, status)}>
      <Row label="Display on">
        <Toggle label="Display on" isOn={isOn} setIsOn={(wanted) => void switchTo(wanted)} disabled={asked !== null} />
      </Row>
    </Group>
  );
};

const QuickControls = ({ settings, status }: QuickControlsProps) => (
  <ResourceView<Settings>
    resource={settings}
    errorTitle="Couldn't load the settings"
    skeleton={
      <Group title="Layout">
        <Skeleton rows={4} />
      </Group>
    }
  >
    {({ layout, brightness }) => (
      <>
        <PowerSwitch settings={settings} status={status} />
        <Group title="Layout" note={explainLayout(status)}>
          <ChoiceList
            label="Layout"
            options={LAYOUT_OPTIONS}
            value={layout}
            setValue={(chosen) => void settings.change({ layout: chosen })}
          />
        </Group>

        <Group note={explainBrightness(status)}>
          <Slider
            label="Brightness"
            min={1}
            max={100}
            value={brightness}
            setValue={(chosen) => void settings.change({ brightness: chosen })}
            format={(percent) => `${percent}%`}
          />
        </Group>
      </>
    )}
  </ResourceView>
);

export default QuickControls;
