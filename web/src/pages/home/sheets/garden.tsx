import { toScreenPicture } from "../../../api/display";
import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import Note from "../../../components/Note";
import Placeholder from "../../../components/Placeholder";
import Sheet from "../../../components/Sheet";
import SwitchRow from "../../../components/SwitchRow";
import WhenLoaded from "../../../components/WhenLoaded";
import Word from "../../../components/Word";
import { navigate } from "../../../router/router";
import PanelPicture from "../PanelPicture";
import { usePictureVersion } from "../usePictureVersion";

/** What is written over the garden of the books. */
const GardenSheet = () => {
  const settings = useSettings();
  const { change, answered } = settings;
  const version = usePictureVersion(answered, useStatus().data?.time);

  return (
    <Sheet title="Garden">
      <WhenLoaded
        resource={settings}
        failure="The settings couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={3} />}
        isPart
      >
        {({ garden }) => (
          <>
            <PanelPicture src={toScreenPicture("garden", version)} words="A flower and a star for every book" />
            <SwitchRow
              name="Show the time"
              isOn={garden.clock_shown}
              setIsOn={(isOn) => void change({ garden: { clock_shown: isOn } })}
            />
            <SwitchRow
              name="Show the number of books"
              note="How many you have read this year"
              isOn={garden.count_shown}
              setIsOn={(isOn) => void change({ garden: { count_shown: isOn } })}
            />
            <Note isSmall>
              It grows with your{" "}
              <Word action={() => navigate("books")} stop=".">
                books
              </Word>
            </Note>
          </>
        )}
      </WhenLoaded>
    </Sheet>
  );
};

export default GardenSheet;
