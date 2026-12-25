import type { ReactNode } from "react";

import { useSettings } from "../../api/settings";
import type { Settings } from "../../api/types";
import Placeholder from "../../components/Placeholder";
import WhenLoaded from "../../components/WhenLoaded";

interface WithSettingsProps {
  /** How many rows are coming. */
  rows: number;
  children: (settings: Settings) => ReactNode;
}

/** Shows its children once the settings are known. */
const WithSettings = ({ rows, children }: WithSettingsProps) => (
  <WhenLoaded
    resource={useSettings()}
    failure="The settings couldn't be loaded."
    placeholder={<Placeholder kind="rows" count={rows} />}
    isPart
  >
    {children}
  </WhenLoaded>
);

export default WithSettings;
