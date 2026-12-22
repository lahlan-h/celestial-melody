import { useSettings } from "../../../api/settings";
import { useStatus } from "../../../api/status";
import type { Status } from "../../../api/types";
import Placeholder from "../../../components/Placeholder";
import SelectRow from "../../../components/SelectRow";
import Sheet from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { openSheet } from "../../../router/sheets";
import { listFacts } from "../facts";
import WithSettings from "../WithSettings";
import styles from "./device.module.css";

const TestPattern = ({ patterns }: { patterns: Status["display"]["scenes"] }) => {
  const { change } = useSettings();

  return (
    <WithSettings rows={1}>
      {({ test_pattern: shown }) => (
        <SelectRow
          name="Test pattern"
          note="To check the lights"
          choices={[
            { value: "", name: "None" },
            ...patterns.map((pattern) => ({
              value: pattern,
              name: pattern.charAt(0).toUpperCase() + pattern.slice(1),
            })),
          ]}
          value={shown}
          setValue={(pattern) => void change({ test_pattern: pattern })}
        />
      )}
    </WithSettings>
  );
};

/** The display's own numbers, a way to check its lights, and the way to give it to somebody else. */
const Device = () => (
  <Sheet title="About this display">
    <WhenLoaded
      resource={useStatus()}
      failure="The display's details couldn't be loaded."
      placeholder={<Placeholder kind="rows" count={6} />}
      isPart
    >
      {(status) => (
        <>
          <dl className={styles.facts}>
            {listFacts(status).map(({ name, value, isWarning }) => (
              <div key={name} className={styles.fact}>
                <dt>{name}</dt>
                <dd className={isWarning ? styles.warning : undefined}>{value}</dd>
              </div>
            ))}
          </dl>
          <TestPattern patterns={status.display.scenes} />
        </>
      )}
    </WhenLoaded>
    <TextButton text="Reset this display" isDanger action={() => openSheet("reset-display")} />
  </Sheet>
);

export default Device;
