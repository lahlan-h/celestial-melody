import { useSettings } from "../../api/settings";
import { useStatus } from "../../api/status";
import type { Settings } from "../../api/types";
import ChoiceList from "../../components/ChoiceList";
import Group from "../../components/Group";
import Row from "../../components/Row";
import Segmented, { type Option } from "../../components/Segmented";
import Slider from "../../components/Slider";
import Toggle from "../../components/Toggle";
import { describeShowing } from "../../display/describeShowing";
import { formatCount } from "../../display/format";
import { LAYOUT_OPTIONS } from "../../display/options";
import { formatInterval, listIntervals } from "./intervals";
import SettingsSection, { WithSettings } from "./SettingsSection";

type Photos = Settings["photos"];

const OVERLAYS: readonly Option<Photos["overlay"]>[] = [
  { value: "none", name: "Nothing", detail: "Only the photo" },
  { value: "clock", name: "Clock", detail: "The time, small in a corner" },
  { value: "clock-weather", name: "Clock and weather", detail: "The time, with a glance at the weather" },
];

const ORDERS: readonly Option<Photos["order"]>[] = [
  { value: "ordered", name: "In order" },
  { value: "shuffled", name: "Shuffled" },
];

const TRANSITIONS: readonly Option<Photos["transition"]>[] = [
  { value: "crossfade", name: "Crossfade" },
  { value: "fade", name: "Fade" },
  { value: "cut", name: "Cut" },
];

const TRANSITION_NOTES: Record<Photos["transition"], string> = {
  crossfade: "Each photo melts into the next.",
  fade: "Each photo goes dark before the next one appears.",
  cut: "Each photo changes to the next at once.",
};

const MOST_PHOTOS_BETWEEN_INFO = 20;

/** What the panel shows and how the slideshow goes. */
const DisplaySettings = () => {
  const { change } = useSettings();
  const { data: status } = useStatus();
  const changePhotos = (photos: Partial<Photos>) => void change({ photos });

  return (
    <SettingsSection title="Display">
      <WithSettings>
        {(settings) => {
          const { layout, photos, clock } = settings;
          const showing = status && describeShowing(status, settings, undefined);
          const intervals = listIntervals(photos.interval_seconds);

          return (
            <>
              <Group title="Layout" note={showing && `Showing now: ${showing.title}. ${showing.reason}`}>
                <ChoiceList
                  label="Layout"
                  options={LAYOUT_OPTIONS}
                  value={layout}
                  setValue={(chosen) => void change({ layout: chosen })}
                />
              </Group>

              <Group title="On top of photos">
                <ChoiceList
                  label="On top of photos"
                  options={OVERLAYS}
                  value={photos.overlay}
                  setValue={(overlay) => changePhotos({ overlay })}
                />
              </Group>

              <Group title="Slideshow" note={TRANSITION_NOTES[photos.transition]}>
                <Slider
                  label="Show each photo for"
                  min={0}
                  max={intervals.length - 1}
                  value={intervals.indexOf(photos.interval_seconds)}
                  setValue={(index) => changePhotos({ interval_seconds: intervals[index]! })}
                  format={(index) => formatInterval(intervals[index]!)}
                />
                <Segmented
                  label="Order"
                  options={ORDERS}
                  value={photos.order}
                  setValue={(order) => changePhotos({ order })}
                />
                <Segmented
                  label="Between photos"
                  options={TRANSITIONS}
                  value={photos.transition}
                  setValue={(transition) => changePhotos({ transition })}
                />
              </Group>

              <Group
                title="Info cards"
                note="In the Photos and info layout, the time, weather, quote and sunrise play once through between photos."
              >
                <Slider
                  label="Play them after every"
                  min={1}
                  max={Math.max(MOST_PHOTOS_BETWEEN_INFO, photos.info_every)}
                  value={photos.info_every}
                  setValue={(infoEvery) => changePhotos({ info_every: infoEvery })}
                  format={(count) => formatCount(count, "photo")}
                />
              </Group>

              <Group title="Quotes" note="A new one each day, with the clock and among the info cards.">
                <Row label="Quote of the day">
                  <Toggle
                    label="Quote of the day"
                    isOn={clock.quote}
                    setIsOn={(quote) => void change({ clock: { quote } })}
                  />
                </Row>
              </Group>
            </>
          );
        }}
      </WithSettings>
    </SettingsSection>
  );
};

export default DisplaySettings;
