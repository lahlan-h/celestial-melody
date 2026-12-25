import { useState } from "react";

import { asSentence, send, toApiError } from "../../../api/client";
import { useStatus } from "../../../api/status";
import type { ReleaseNotes, Status, UpdaterStatus } from "../../../api/types";
import { useResource } from "../../../api/useResource";
import Actions from "../../../components/Actions";
import Note from "../../../components/Note";
import Placeholder from "../../../components/Placeholder";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import ProgressBar from "../../../components/ProgressBar";
import RowGroup from "../../../components/RowGroup";
import Sheet from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { formatAgo } from "../../../display/format";
import { openSheet } from "../../../router/sheets";
import styles from "../settings.module.css";
import { describeResult, findWayBack, INSTALL_STEPS, readUpdateNews, readUpdateState } from "../updateState";
import { UPDATE_LIMIT_MS, useShowUpdater } from "../useShowUpdater";

const Installing = ({ stepIndex }: { stepIndex: number }) => {
  const step = INSTALL_STEPS[stepIndex]?.text ?? "Installing";

  return (
    <>
      <p className={styles.statement} aria-live="polite">
        <strong>Installing an update.</strong> {step}…
      </p>
      <div className={styles.progress}>
        <ProgressBar label="Installing an update" done={(stepIndex + 1) / (INSTALL_STEPS.length + 1)} />
      </div>
      <Note>
        This takes a few minutes, so keep the display plugged in. It goes dark for about a minute while it restarts,
        and this page comes back by itself.
      </Note>
    </>
  );
};

const Reverting = () => (
  <>
    <p className={styles.statement} aria-live="polite">
      <strong>Going back to the version before.</strong>
    </p>
    <Note>
      The display restarts, which takes a minute or two, so keep it plugged in. This page comes back by itself.
    </Note>
  </>
);

const WhatIsNew = ({ title, notes }: { title: string; notes: string[] }) =>
  notes.length > 0 && (
    <RowGroup title={title}>
      <ul className={styles.notes}>
        {notes.map((note, index) => (
          <li key={index}>{note}</li>
        ))}
      </ul>
    </RowGroup>
  );

/** What the running version brought. When it cannot be loaded nothing is missed, so nothing is said. */
const WhatWasNew = ({ version }: { version: string }) => {
  const { data } = useResource<ReleaseNotes>("/api/release-notes");
  // Right after an update the answer kept from before is still the old version's
  return data?.version === version && <WhatIsNew title={`What's new in ${version}`} notes={data.notes} />;
};

/** The version there is, how the last update went and whether there is a newer one. */
const Standing = ({ status, updater }: { status: Status; updater: UpdaterStatus }) => {
  const state = readUpdateState(status.updater);
  const last = updater.last_result && describeResult(updater.last_result);
  const checked = updater.checked_at === "" ? "" : `Checked ${formatAgo(updater.checked_at)}.`;

  if (last && readUpdateNews(status.updater) === "failed") {
    return (
      <>
        <p className={styles.statement}>
          <span className={styles.failed}>{last.title}.</span> The display is working normally.
        </p>
        <Note>{last.reason && `${asSentence(last.reason)} `}Your photos and settings are as they were.</Note>
      </>
    );
  }

  // How the display came to the version it has: by an install that went well, or by going back
  const arrival = last && updater.last_result?.to_version === status.version && (
    <Note isSmall>
      {last.title} {formatAgo(updater.last_result.at)}.
    </Note>
  );

  switch (state.kind) {
    case "available":
      return (
        <>
          <p className={styles.statement}>
            <strong>Version {state.version} is ready.</strong> You have {status.version}.
          </p>
          <Note>It takes a few minutes, and your photos and settings stay as they are.</Note>
          {arrival}
          {state.checkFailure && (
            <Note isSmall>Couldn't check for anything newer. {asSentence(state.checkFailure)}</Note>
          )}
        </>
      );
    case "check-failed":
      return (
        <>
          <p className={styles.statement}>You have version {status.version}.</p>
          <Note isWarning>Couldn't check for an update. {asSentence(state.reason)}</Note>
        </>
      );
    case "up-to-date":
      return (
        <>
          <p className={styles.statement}>You have version {status.version}, the latest.</p>
          <Note>{checked}</Note>
          {arrival}
        </>
      );
    default:
      return (
        <>
          <p className={styles.statement}>You have version {status.version}.</p>
          <Note>{checked || "It hasn't looked for a newer one since it started."}</Note>
          {arrival}
        </>
      );
  }
};

const Software = ({ status }: { status: Status }) => {
  const showUpdater = useShowUpdater();
  const [asked, setAsked] = useState<"check" | "install" | null>(null);
  const [refusal, setRefusal] = useState("");
  const state = readUpdateState(status.updater);
  const updater = status.updater.status;

  if (state.kind === "unavailable" || updater === null) {
    return (
      <>
        <p className={styles.statement}>You have version {status.version}.</p>
        <Note>Updates aren't available right now. Everything else carries on.</Note>
        <WhatWasNew version={status.version} />
      </>
    );
  }
  if (state.kind === "reverting") return <Reverting />;
  if (state.kind === "installing") return <Installing stepIndex={state.stepIndex} />;

  const act = async (action: "check" | "install") => {
    setAsked(action);
    setRefusal("");
    try {
      showUpdater(
        await send<UpdaterStatus>("POST", `/api/update/${action}`, {}, { quiet: true, limitMs: UPDATE_LIMIT_MS }),
      );
    } catch (error) {
      setRefusal(toApiError(error).message);
    } finally {
      setAsked(null);
    }
  };

  const wayBack = findWayBack(updater);
  const check = {
    text: "Check for updates",
    busyText: "Checking…",
    isBusy: state.kind === "checking" || asked === "check",
    disabled: asked !== null,
    action: () => void act("check"),
  };

  return (
    <>
      <Standing status={status} updater={updater} />
      {!updater.data_usable && (
        <Note isWarning>
          The display can't write to its memory card, so it has nowhere to put a new version. Unplug it, wait ten
          seconds and plug it in again: it repairs the card as it starts.
        </Note>
      )}
      {state.kind === "available" && <WhatIsNew title="What's new" notes={updater.available?.notes ?? []} />}
      <Problem text={refusal} />
      <Actions>
        {state.kind === "available" ? (
          <PrimaryButton
            text={readUpdateNews(status.updater) === "failed" ? "Try again" : "Install now"}
            busyText="Starting…"
            isBusy={asked === "install"}
            disabled={!updater.data_usable || asked !== null}
            action={() => void act("install")}
          />
        ) : (
          <PrimaryButton {...check} />
        )}
      </Actions>
      <div className={styles.choices}>
        {wayBack !== null && (
          <TextButton text={`Go back to ${wayBack}`} disabled={check.isBusy} action={() => openSheet("go-back")} />
        )}
        {state.kind === "available" && <TextButton {...check} />}
      </div>
      {updater.available === null && <WhatWasNew version={status.version} />}
    </>
  );
};

/** The running version, and the way to a newer one or back. */
const SoftwareSheet = () => (
  <Sheet title="Software">
    <WhenLoaded
      resource={useStatus()}
      failure="The version couldn't be loaded."
      placeholder={<Placeholder kind="rows" count={2} />}
      isPart
    >
      {(status) => <Software status={status} />}
    </WhenLoaded>
  </Sheet>
);

export default SoftwareSheet;
