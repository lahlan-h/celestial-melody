import { useState } from "react";

import { useSettings } from "../../../api/settings";
import type { Place } from "../../../api/types";
import OpenRow from "../../../components/OpenRow";
import Placeholder from "../../../components/Placeholder";
import SelectRow from "../../../components/SelectRow";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import WhenLoaded from "../../../components/WhenLoaded";
import { describePlace } from "../../../display/describePlace";
import { notify } from "../../../messages";
import PlaceSearch from "../PlaceSearch";
import { refreshWeather } from "../weatherReport";

const UNITS = [
  { value: "celsius", name: "Celsius" },
  { value: "fahrenheit", name: "Fahrenheit" },
] as const;

const TIMES = [
  { value: "twelve", name: "AM and PM" },
  { value: "twenty-four", name: "24-hour" },
] as const;

/** Where the display is, and how it writes what depends on that. */
const PlaceSheet = () => {
  const settings = useSettings();
  const { change, save } = settings;
  const leave = useLeaveSheet();
  const [isChanging, setIsChanging] = useState(false);

  const choosePlace = async (place: Place) => {
    await save({ weather: { place } });
    void refreshWeather();
    leave();
    notify(`The display is in ${place.name}`);
  };

  const chooseUnits = async (units: (typeof UNITS)[number]["value"]) => {
    if (await change({ weather: { units } })) void refreshWeather();
  };

  return (
    <Sheet title="Place and units">
      <WhenLoaded
        resource={settings}
        failure="The settings couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={3} />}
        isPart
      >
        {({ weather: { place, units }, clock }) => (
          <>
            {place && !isChanging ? (
              <OpenRow
                name={place.name}
                note={describePlace(place)}
                hint="Change"
                action={() => setIsChanging(true)}
              />
            ) : (
              <PlaceSearch label={place ? "New place" : "Place"} autoFocus={isChanging} choose={choosePlace} />
            )}
            <SelectRow
              name="Temperature"
              choices={UNITS}
              value={units}
              setValue={(chosen) => void chooseUnits(chosen)}
            />
            <SelectRow
              name="Time"
              choices={TIMES}
              value={clock.twenty_four_hour ? "twenty-four" : "twelve"}
              setValue={(chosen) => void change({ clock: { twenty_four_hour: chosen === "twenty-four" } })}
            />
          </>
        )}
      </WhenLoaded>
    </Sheet>
  );
};

export default PlaceSheet;
