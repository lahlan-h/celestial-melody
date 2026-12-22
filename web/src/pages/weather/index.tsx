import { useSettings } from "../../api/settings";
import type { Weather as WeatherReport } from "../../api/types";
import { useResource } from "../../api/useResource";
import Button from "../../components/Button";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import Page from "../../components/Page";
import ResourceView from "../../components/ResourceView";
import Skeleton from "../../components/Skeleton";
import { describePlace } from "../../display/describePlace";
import { navigate } from "../../router/router";
import Forecast from "./Forecast";

// The display answers from what it already has. This is short because a place that has just been chosen has
// its weather a few seconds later.
const WEATHER_POLL_MS = 10_000;

const goToPlace = () => navigate("settings", "weather");

const Weather = () => {
  const weather = useResource<WeatherReport>("/api/weather", { pollMs: WEATHER_POLL_MS });
  const { data: settings } = useSettings();
  const place = weather.data?.place;

  return (
    <Page>
      <Heading title={place?.name ?? "Weather"} blurb={place ? describePlace(place) : undefined} />
      <ResourceView
        resource={weather}
        errorTitle="Couldn't load the weather"
        skeleton={
          <>
            <Group title="Now">
              <Skeleton rows={5} />
            </Group>
            <Group title="Coming days">
              <Skeleton rows={7} />
            </Group>
          </>
        }
      >
        {(report) => {
          if (report.place === null) {
            return (
              <EmptyState
                title="No place chosen yet"
                text="Choose where the display is to see the weather here and on the display."
              >
                <Button text="Choose a place" action={goToPlace} />
              </EmptyState>
            );
          }
          if (report.current === null && report.daily.length === 0) {
            return report.error ? (
              <EmptyState title="No weather yet" text={`${report.error} The display keeps trying by itself.`}>
                <Button tone="plain" text="Change the place" action={goToPlace} />
              </EmptyState>
            ) : (
              <EmptyState
                title="Getting the weather"
                text="The display is fetching the forecast. It shows up here in a moment."
              />
            );
          }
          return <Forecast weather={report} isTwentyFourHour={settings?.clock.twenty_four_hour ?? false} />;
        }}
      </ResourceView>
    </Page>
  );
};

export default Weather;
