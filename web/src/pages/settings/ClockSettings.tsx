import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import Group from "../../components/Group";
import Notice from "../../components/Notice";
import Row from "../../components/Row";
import Segmented from "../../components/Segmented";
import { formatTime, readTime } from "../../display/format";
import { toHref } from "../../router/router";
import SettingsSection, { WithSettings } from "./SettingsSection";

const HOURS = [
  { value: "12", name: "12-hour" },
  { value: "24", name: "24-hour" },
] as const;

/** How the display writes the time, and whose time it is. */
const ClockSettings = () => {
  const { change } = useSettings();
  const time = useStatus().data?.time;

  return (
    <SettingsSection title="Clock">
      <WithSettings>
        {({ clock, weather }) => (
          <>
            {time?.synced === false && (
              <Notice tone="warning" title="The clock isn't set yet">
                The display sets it from the internet. Until then it shows dashes rather than a wrong time.
              </Notice>
            )}
            <Group>
              <Segmented
                label="Show the time as"
                options={HOURS}
                value={clock.twenty_four_hour ? "24" : "12"}
                setValue={(hours) => void change({ clock: { twenty_four_hour: hours === "24" } })}
              />
              {time && (
                <Row
                  label="Time on the display"
                  value={time.synced ? formatTime(readTime(time.now), clock.twenty_four_hour) : "Not set yet"}
                />
              )}
            </Group>
            <Group
              note={
                weather.place
                  ? "The time zone comes from the place chosen for the weather."
                  : "Choose a place for the weather and the clock follows its time zone."
              }
            >
              {time && <Row label="Time zone" value={time.zone.replaceAll("_", " ")} />}
              <Row
                label="Place"
                value={weather.place?.name ?? "None chosen"}
                href={toHref("settings", "weather")}
              />
            </Group>
          </>
        )}
      </WithSettings>
    </SettingsSection>
  );
};

export default ClockSettings;
