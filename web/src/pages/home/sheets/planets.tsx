import { useState } from "react";

import { toScreenPicture, toWidgetPicture } from "../../../api/display";
import { useSettings } from "../../../api/settings";
import { useBooks } from "../../../api/books";
import { useStatus } from "../../../api/status";
import type { Settings, Widget } from "../../../api/types";
import Note from "../../../components/Note";
import PictureButton from "../../../components/PictureButton";
import Placeholder from "../../../components/Placeholder";
import SelectRow from "../../../components/SelectRow";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import WhenLoaded from "../../../components/WhenLoaded";
import Word from "../../../components/Word";
import { capitalise } from "../../../display/format";
import {
  CORNER_NAMES,
  COUNTDOWN_CHOICES,
  nameMiddle,
  needsPlace,
  needsTarget,
  PLANETS_VIEW_CHOICES,
  readCorners,
  WIDGET_NAMES,
  WIDGETS,
} from "../../../display/options";
import { openSheet } from "../../../router/sheets";
import { fillCorner } from "../corners";
import PanelPicture from "../PanelPicture";
import { usePictureVersion } from "../usePictureVersion";
import styles from "./planets.module.css";

/** What the Planets screen has in its middle, and what stands round that: the four corners, the orbits and the trails. */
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
  const corners = readCorners(settings.planets);
  const { orbits, trails, christmas_countdown: countdown } = settings.planets;
  const view = nameMiddle(settings.planets);
  const { data: status } = useStatus();
  const isCountdownOffered = status?.display.christmas_countdown_offered;
  // The first choice is no corner
  const countingCorner = isCountdownOffered ? COUNTDOWN_CHOICES.findIndex(({ value }) => value === countdown) - 1 : -1;
  const hasPlace = settings.weather.place !== null;
  const books = useBooks().data;
  const isWithoutTarget = books?.target === null;
  const version = usePictureVersion(answered, status?.time, books);
  const [corner, setCorner] = useState(0);
  const [swappedWith, setSwappedWith] = useState<number | null>(null);
  const cornerName = CORNER_NAMES[corner]!;

  const nameContent = (index: number) =>
    index === countingCorner ? "Christmas countdown" : WIDGET_NAMES[corners[index]!];

  const fill = async (widget: Widget) => {
    const { swappedWith: other, ...filled } = fillCorner(settings.planets, corner, widget);
    setSwappedWith(other);
    // A refused change goes back by itself, and then nothing was swapped
    if (!(await change({ planets: filled }))) setSwappedWith(null);
  };

  return (
    <>
      <PanelPicture
        src={toScreenPicture("planets", version)}
        words={swappedWith === null ? `${capitalise(cornerName)} shows` : `Swapped with the ${CORNER_NAMES[swappedWith]}`}
      >
        <div role="group" aria-label="Which corner">
          {CORNER_NAMES.map((name, index) => (
            <button
              key={name}
              type="button"
              className={styles.corner}
              data-corner={name}
              aria-label={`${capitalise(name)}: ${nameContent(index)}`}
              aria-pressed={index === corner}
              onClick={() => {
                setCorner(index);
                setSwappedWith(null);
              }}
            >
              <span className={styles.mark} />
              {corners[index] === "none" && index !== corner && index !== countingCorner && (
                <span className={styles.plus}>+</span>
              )}
            </button>
          ))}
        </div>
      </PanelPicture>

      <div className={styles.widgets} role="group" aria-label={`What the ${cornerName} shows`}>
        {WIDGETS.map((widget) => (
          <PictureButton
            key={widget}
            shape="widget"
            name={WIDGET_NAMES[widget]}
            src={toWidgetPicture(widget, version)}
            isChosen={corners[corner] === widget}
            action={() => void fill(widget)}
            disabled={(!hasPlace && needsPlace(widget)) || (isWithoutTarget && needsTarget(widget))}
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
      {isWithoutTarget && (
        <Note isSmall>
          Target read and Books to go stay blank until the year has a{" "}
          <Word action={() => openSheet("reading-target")} stop=".">
            target
          </Word>
        </Note>
      )}

      <div className={styles.switches}>
        <SelectRow
          name="In the middle"
          choices={PLANETS_VIEW_CHOICES}
          value={view}
          setValue={(chosen) => void change({ planets: { view: chosen } })}
        />
        {isCountdownOffered && (
          <SelectRow
            name="Christmas countdown"
            note="In place of what that corner shows, until 24 December"
            choices={COUNTDOWN_CHOICES}
            value={countdown}
            setValue={(corner) => void change({ planets: { christmas_countdown: corner } })}
          />
        )}
        {view === "planets" && (
          <>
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
          </>
        )}
      </div>
    </>
  );
};

export default PlanetsSheet;
