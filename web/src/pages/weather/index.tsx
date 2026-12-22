import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { Weather as WeatherReport } from "../../api/types";
import { useResource } from "../../api/useResource";
import Actions from "../../components/Actions";
import Note from "../../components/Note";
import Placeholder from "../../components/Placeholder";
import PrimaryButton from "../../components/PrimaryButton";
import Sentence from "../../components/Sentence";
import WhenLoaded from "../../components/WhenLoaded";
import Word from "../../components/Word";
import { openSheet } from "../../router/sheets";
import Credit from "./Credit";
import Forecast from "./Forecast";
import styles from "./Weather.module.css";
import { WEATHER_PATH } from "./weatherReport";

// The display answers from what it already has. This is short because a place that has just been chosen has
// its weather a few seconds later.
const WEATHER_POLL_MS = 10_000;

const openPlace = () => openSheet("place");

const Weather = () => {
  const weather = useResource<WeatherReport>(WEATHER_PATH, { pollMs: WEATHER_POLL_MS });
  const { data: settings } = useSettings();
  // Without the internet since it was plugged in, the display does not know the time
  const isClockSet = useStatus().data?.time?.synced ?? true;
  const isTwentyFourHour = settings?.clock.twenty_four_hour ?? false;

  return (
    <WhenLoaded
      resource={weather}
      failure="The weather couldn't be loaded."
      placeholder={
        <div className={styles.loading}>
          <Placeholder kind="picture" shape="4 / 3" />
          <Placeholder kind="rows" count={4} />
        </div>
      }
    >
      {(report) => {
        const { place, current, hourly, daily, fetched_at: fetchedAt, error } = report;
        if (place === null) return <NoPlace />;
        if (current !== null && hourly.length > 0 && daily.length > 0) {
          return <Forecast report={report} isTwentyFourHour={isTwentyFourHour} />;
        }
        const name = (
          <Word action={openPlace} stop=".">
            {place.name}
          </Word>
        );
        if (fetchedAt !== null) {
          return (
            <>
              <Sentence>There is no newer weather for {name}</Sentence>
              <Note>
                {isClockSet
                  ? "The last forecast has run out."
                  : "The display's clock isn't set yet, so it can't tell which hours of its last forecast are over."}{" "}
                {error && `${error} `}The display keeps trying by itself.
              </Note>
              <Credit report={report} isTwentyFourHour={isTwentyFourHour} now={Date.now()} />
            </>
          );
        }
        return error ? (
          <>
            <Sentence>There is no weather yet for {name}</Sentence>
            <Note>{error} The display keeps trying by itself.</Note>
          </>
        ) : (
          <>
            <Sentence isLive>Getting the weather for {name}</Sentence>
            <Note>It shows up here in a moment.</Note>
          </>
        );
      }}
    </WhenLoaded>
  );
};

const NoPlace = () => (
  <>
    <Sentence>Where is the display? Choose a place to see its weather.</Sentence>
    <Actions>
      <PrimaryButton text="Choose a place" action={openPlace} />
    </Actions>
    <Note>The clock follows that place&apos;s time too.</Note>
  </>
);

export default Weather;
