import { useState } from "react";

import { send } from "../../../api/client";
import { useStatus } from "../../../api/status";
import type { UpdaterStatus } from "../../../api/types";
import ConfirmSheet from "../../../components/ConfirmSheet";
import { useGate } from "../../../gateActions";
import { findWayBack } from "../updateState";
import { UPDATE_LIMIT_MS, useShowUpdater } from "../useShowUpdater";

/** Asks before going back to the version there was before. */
const GoBack = () => {
  const { data: status } = useStatus();
  const { expectRestart } = useGate();
  const showUpdater = useShowUpdater();
  const updater = status?.updater.status;
  // Once the display is on its way there is no way back any more, and the question is still to be seen for a moment
  const [wayBack] = useState((updater && findWayBack(updater)) ?? "the version before");

  return (
    <ConfirmSheet
      title={`Go back to ${wayBack}?`}
      text="The display restarts, which takes a minute or two. Your photos and settings are kept."
      confirmText="Go back"
      busyText="Going back…"
      keepText={status ? `Keep ${status.version}` : undefined}
      onConfirm={async () => {
        showUpdater(
          await send<UpdaterStatus>("POST", "/api/update/revert", {}, { quiet: true, limitMs: UPDATE_LIMIT_MS }),
        );
        expectRestart();
      }}
    />
  );
};

export default GoBack;
