import { useSettings } from "../../api/settings";
import type { SettingsPatch } from "../../api/types";
import { setResource } from "../../api/useResource";
import Action from "../../components/Action";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Row from "../../components/Row";
import Segmented from "../../components/Segmented";
import { describePlace } from "../../display/describePlace";
import PlaceSearch from "./PlaceSearch";
import SettingsSection, { WithSettings } from "./SettingsSection";

const UNITS = [
  { value: "celsius", name: "Celsius" },
  { value: "fahrenheit", name: "Fahrenheit" },
] as const;

/** Where the display is, and the units its weather is written in. */
const WeatherSettings = () => {
  const { change } = useSettings();

  const changeWeather = async (weather: NonNullable<SettingsPatch["weather"]>) => {
    const isTaken = await change({ weather });
    // What the Weather page remembers is of the place or in the units before
    if (isTaken) setResource("/api/weather", undefined);
    return isTaken;
  };

  return (
    <SettingsSection title="Weather">
      <WithSettings>
        {({ weather: { place, units } }) => (
          <>
            <Group
              title="Place"
              note={
                place
                  ? "The display's clock follows this place too. Without a place it shows no weather."
                  : "The display's clock follows the place you choose too."
              }
            >
              {place ? (
                <>
                  <Row label={place.name} detail={describePlace(place)} value="✓ Chosen" isGood />
                  <Action text="Clear the place" isDestructive action={() => void changeWeather({ place: null })} />
                </>
              ) : (
                <EmptyState title="No place chosen yet" text="Search for where the display is to see its weather." />
              )}
            </Group>

            <PlaceSearch chosen={place} choose={(found) => changeWeather({ place: found })} />

            <Group>
              <Segmented
                label="Units"
                options={UNITS}
                value={units}
                setValue={(chosen) => void changeWeather({ units: chosen })}
              />
            </Group>
          </>
        )}
      </WithSettings>
    </SettingsSection>
  );
};

export default WeatherSettings;
