import type { useSettings } from "../../api/settings";
import type { Settings, Status } from "../../api/types";
import ChoiceList from "../../components/ChoiceList";
import Group from "../../components/Group";
import ResourceView from "../../components/ResourceView";
import Skeleton from "../../components/Skeleton";
import Slider from "../../components/Slider";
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
