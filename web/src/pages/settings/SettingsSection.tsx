import type { ReactNode } from "react";

import { useSettings } from "../../api/settings";
import type { Settings } from "../../api/types";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import LandingIcon from "../../components/LandingIcon";
import Page from "../../components/Page";
import ResourceView from "../../components/ResourceView";
import Skeleton from "../../components/Skeleton";
import type { IconName } from "../../theme/icons";
import { toHref } from "../../router/router";
import StorageNotice from "./StorageNotice";

interface SettingsSectionProps {
  title: string;
  blurb?: string;
  icon?: { name: IconName; alt: string };
  children: ReactNode;
}

/** The frame of every section: the way back, its heading and, where there is one, the owner's icon. */
const SettingsSection = ({ title, blurb, icon, children }: SettingsSectionProps) => (
  <Page>
    <Heading
      title={title}
      blurb={blurb}
      back={{ text: "Settings", href: toHref("settings") }}
      icon={icon && <LandingIcon {...icon} />}
    />
    <StorageNotice />
    {children}
  </Page>
);

/** Shows its children once the settings are known. */
export const WithSettings = ({ children }: { children: (settings: Settings) => ReactNode }) => (
  <ResourceView
    resource={useSettings()}
    errorTitle="Couldn't load the settings"
    skeleton={
      <Group>
        <Skeleton rows={4} />
      </Group>
    }
  >
    {children}
  </ResourceView>
);

export default SettingsSection;
