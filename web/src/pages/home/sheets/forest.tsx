import { toForestPicture, toScreenPicture } from "../../../api/display";
import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import type { Forests, Settings } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import Note from "../../../components/Note";
import PictureButton from "../../../components/PictureButton";
import Placeholder from "../../../components/Placeholder";
import RowGroup from "../../../components/RowGroup";
import SelectRow from "../../../components/SelectRow";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import WhenLoaded from "../../../components/WhenLoaded";
import Word from "../../../components/Word";
import { CLOCK_POSITION_NAMES, CLOCK_POSITIONS, CLOCK_SIZES, nameForest } from "../../../display/options";
import { openSheet } from "../../../router/sheets";
import ColorRow from "../ColorRow";
import PanelPicture from "../PanelPicture";
import { usePictureVersion } from "../usePictureVersion";
import styles from "./forest.module.css";

/** Which forest the display shows, and the clock that stands in it. */
const ForestSheet = () => {
  const settings = useSettings();

  return (
    <Sheet title="Forest and clock">
      <WhenLoaded
        resource={settings}
        failure="The settings couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={6} />}
        isPart
      >
        {(chosen) => <ForestForm settings={chosen} answered={settings.answered} change={settings.change} />}
      </WhenLoaded>
    </Sheet>
  );
};

interface ForestFormProps {
  settings: Settings;
  answered: Settings | undefined;
  change: ReturnType<typeof useSettings>["change"];
}

const ForestForm = ({ settings, answered, change: changeSettings }: ForestFormProps) => {
  const { forest } = settings;
  const forests = useResource<Forests>("/api/forests");
  const { data: status } = useStatus();
  const version = usePictureVersion(answered, status?.time);
  const change = (patch: Partial<Settings["forest"]>) => void changeSettings({ forest: patch });

  return (
    <>
      <PanelPicture
        src={toScreenPicture("forest", version)}
        words={forest.clock_shown ? "Tap where the clock goes" : "The forest without a clock"}
      >
        {forest.clock_shown && (
          <div className={styles.places} role="group" aria-label="Where the clock stands">
            {CLOCK_POSITIONS.map((position) => (
              <button
                key={position}
                type="button"
                className={styles.place}
                aria-label={CLOCK_POSITION_NAMES[position]}
                aria-pressed={position === forest.clock_position}
                onClick={() => change({ clock_position: position })}
              />
            ))}
          </div>
        )}
      </PanelPicture>

      <RowGroup title="Background">
        <WhenLoaded
          resource={forests}
          failure="The backgrounds couldn't be loaded."
          placeholder={<Placeholder kind="rows" count={2} />}
          isPart
        >
          {({ backgrounds }) => (
            <div className={styles.backgrounds} role="group" aria-label="Which background">
              {backgrounds.map((background) => (
                <PictureButton
                  key={background}
                  shape="screen"
                  name={nameForest(background)}
                  src={toForestPicture(background)}
                  isChosen={background === forest.background}
                  action={() => change({ background })}
                />
              ))}
            </div>
          )}
        </WhenLoaded>
      </RowGroup>

      <RowGroup title="Clock">
        <SwitchRow
          name="Show the clock"
          isOn={forest.clock_shown}
          setIsOn={(isOn) => change({ clock_shown: isOn })}
        />
        {forest.clock_shown && (
          <>
            <SelectRow
              name="Size"
              choices={CLOCK_SIZES}
              value={forest.clock_size}
              setValue={(size) => change({ clock_size: size })}
            />
            <ColorRow value={forest.clock_color} setValue={(color) => change({ clock_color: color })} />
            <SwitchRow
              name="Show seconds"
              isOn={forest.clock_seconds}
              setIsOn={(isOn) => change({ clock_seconds: isOn })}
            />
            <SwitchRow
              name="Show the date"
              isOn={forest.clock_date}
              setIsOn={(isOn) => change({ clock_date: isOn })}
            />
            <Note isSmall>
              12 or 24 hours is set with the{" "}
              <Word action={() => openSheet("place")} stop=".">
                place and units
              </Word>
            </Note>
          </>
        )}
      </RowGroup>
    </>
  );
};

export default ForestSheet;
