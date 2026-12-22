import { useSettings } from "../../../api/settings";
import type { Settings } from "../../../api/types";
import Placeholder from "../../../components/Placeholder";
import SelectRow, { type Choice } from "../../../components/SelectRow";
import Sheet from "../../../components/Sheet";
import WhenLoaded from "../../../components/WhenLoaded";
import { listIntervals, listPhotoCounts } from "../intervals";

type PhotoSettings = Settings["photos"];

const ORDERS: readonly Choice<PhotoSettings["order"]>[] = [
  { value: "ordered", name: "As in the album" },
  { value: "shuffled", name: "Shuffled" },
];

const TRANSITIONS: readonly Choice<PhotoSettings["transition"]>[] = [
  { value: "crossfade", name: "Crossfade" },
  { value: "fade", name: "Fade to black" },
  { value: "cut", name: "No fade" },
];

const OVERLAYS: readonly Choice<PhotoSettings["overlay"]>[] = [
  { value: "none", name: "None" },
  { value: "clock", name: "Time" },
  { value: "clock-weather", name: "Time, weather" },
];

const SETTING_COUNT = 5;

/** How the display goes through the photos. */
const PhotoSettingsSheet = () => {
  const settings = useSettings();
  const change = (photos: Partial<PhotoSettings>) => void settings.change({ photos });

  return (
    <Sheet title="Photos">
      <WhenLoaded
        resource={settings}
        failure="These settings couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={SETTING_COUNT} />}
        isPart
      >
        {({ photos }) => (
          <>
            <SelectRow
              name="New photo every"
              choices={listIntervals(photos.interval_seconds)}
              value={photos.interval_seconds}
              setValue={(seconds) => change({ interval_seconds: seconds })}
            />
            <SelectRow
              name="Order"
              choices={ORDERS}
              value={photos.order}
              setValue={(order) => change({ order })}
            />
            <SelectRow
              name="Between photos"
              choices={TRANSITIONS}
              value={photos.transition}
              setValue={(transition) => change({ transition })}
            />
            <SelectRow
              name="Text on photos"
              choices={OVERLAYS}
              value={photos.overlay}
              setValue={(overlay) => change({ overlay })}
            />
            <SelectRow
              name="Planets and Weather too"
              choices={listPhotoCounts(photos.info_every)}
              value={photos.info_every}
              setValue={(count) => change({ info_every: count })}
            />
          </>
        )}
      </WhenLoaded>
    </Sheet>
  );
};

export default PhotoSettingsSheet;
