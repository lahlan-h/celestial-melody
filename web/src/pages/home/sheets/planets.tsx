import { useState } from "react";

import { toScreenPicture, toWidgetPicture } from "../../../api/display";
import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import type { Settings, Widget } from "../../../api/types";
import LedPicture from "../../../components/LedPicture";
import Note from "../../../components/Note";
import PictureButton from "../../../components/PictureButton";
import Placeholder from "../../../components/Placeholder";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import WhenLoaded from "../../../components/WhenLoaded";
import Word from "../../../components/Word";
import { CORNER_NAMES, needsPlace, WIDGET_NAMES, WIDGETS } from "../../../display/options";
import { openSheet } from "../../../router/sheets";
import { placeWidget } from "../corners";
import { usePictureVersion } from "../usePictureVersion";
import styles from "./planets.module.css";

const capitalise = (words: string) => `${words[0]!.toUpperCase()}${words.slice(1)}`;

/** What stands round the planets: the four corners, the orbits and the trails. */
const PlanetsSheet = () => {
  const settings = useSettings();

  return (
    <Sheet title="Corners and orbits">
      <WhenLoaded
        resource={settings}
        failure="The settings couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={6} />}
        isPart
      >
        {(chosen) => <PlanetsForm settings={chosen} answered={settings.answered} change={settings.change} />}
      </WhenLoaded>
    </Sheet>
  );
};

interface PlanetsFormProps {
  settings: Settings;
  answered: Settings | undefined;
  change: ReturnType<typeof useSettings>["change"];
}

const PlanetsForm = ({ settings, answered, change }: PlanetsFormProps) => {
  const { corners, orbits, trails } = settings.planets;
  const hasPlace = settings.weather.place !== null;
  const version = usePictureVersion(answered, useStatus().data?.time);
  const [corner, setCorner] = useState(0);
  const [swappedWith, setSwappedWith] = useState<number | null>(null);
  const cornerName = CORNER_NAMES[corner]!;

  const fillCorner = async (widget: Widget) => {
    const placed = placeWidget(corners, corner, widget);
    setSwappedWith(placed.swappedWith);
    // A refused change goes back by itself, and then nothing was swapped
    if (!(await change({ planets: { corners: placed.corners } }))) setSwappedWith(null);
  };

  return (
    <>
      <div className={styles.picture}>
        <div className={styles.frame} role="group" aria-label="Which corner">
          <LedPicture src={toScreenPicture("planets", version)} alt="" />
          {CORNER_NAMES.map((name, index) => (
            <button
              key={name}
              type="button"
              className={styles.corner}
              data-corner={name}
              aria-label={`${capitalise(name)}: ${WIDGET_NAMES[corners[index]!]}`}
              aria-pressed={index === corner}
              onClick={() => {
                setCorner(index);
                setSwappedWith(null);
              }}
            >
              <span className={styles.mark} />
              {corners[index] === "none" && index !== corner && <span className={styles.plus}>+</span>}
            </button>
          ))}
        </div>
        <p className={styles.words} aria-live="polite">
          {swappedWith === null ? `${capitalise(cornerName)} shows` : `Swapped with the ${CORNER_NAMES[swappedWith]}`}
        </p>
      </div>

      <div className={styles.widgets} role="group" aria-label={`What the ${cornerName} shows`}>
        {WIDGETS.map((widget) => (
          <PictureButton
            key={widget}
            shape="widget"
            name={WIDGET_NAMES[widget]}
            src={toWidgetPicture(widget, version)}
            isChosen={corners[corner] === widget}
            action={() => void fillCorner(widget)}
            disabled={!hasPlace && needsPlace(widget)}
          />
        ))}
      </div>
      {!hasPlace && (
        <Note isSmall>
          The weather and the sun's times stay blank until the display has a{" "}
          <Word action={() => openSheet("place")} stop=".">
            place
          </Word>
        </Note>
      )}

      <div className={styles.switches}>
        <SwitchRow
          name="Show orbits"
          isOn={orbits}
          setIsOn={(isOn) => void change({ planets: { orbits: isOn } })}
        />
        <SwitchRow
          name="Show trails"
          isOn={trails}
          setIsOn={(isOn) => void change({ planets: { trails: isOn } })}
        />
      </div>
    </>
  );
};

export default PlanetsSheet;
