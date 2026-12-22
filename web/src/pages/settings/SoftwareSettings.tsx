import { useState } from "react";

import { asSentence, send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { Status, UpdaterStatus } from "../../api/types";
import Action from "../../components/Action";
import Button from "../../components/Button";
import ConfirmDialog from "../../components/ConfirmDialog";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Notice from "../../components/Notice";
import Progress from "../../components/Progress";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import Skeleton from "../../components/Skeleton";
import { notifyError } from "../../components/Toasts";
import { formatAgo } from "../../display/format";
import { useGate } from "../../gateActions";
import SettingsSection from "./SettingsSection";
import { describeResult, findWayBack, INSTALL_STEPS, readUpdateState, type UpdateState } from "./updateState";

const explain = (state: UpdateState): string | undefined => {
  switch (state.kind) {
    case "available":
      return state.checkFailure === ""
        ? "Installing takes a few minutes. The display then restarts by itself."
        : `Couldn't check for anything newer. ${asSentence(state.checkFailure)}`;
    case "up-to-date":
      return "The display is up to date.";
    case "never-checked":
      return "Nothing has been checked since the display started.";
    case "check-failed":
      return `Couldn't check for an update. ${asSentence(state.reason)}`;
    case "checking":
      return "Checking for an update…";
    default:
      return undefined;
  }
};

const Installing = ({ stepIndex }: { stepIndex: number }) => (
  <>
    <Notice tone="info" title="Keep the display switched on">
      A blue light circles in the corner of the display while the new version downloads, which takes a few minutes.
      The display then restarts by itself. This page waits for it and carries on when it is back.
    </Notice>
    <Group title="Installing">
      <Progress label={`${INSTALL_STEPS[stepIndex]?.text ?? "Installing"}…`} done={null} />
      {INSTALL_STEPS.map(({ phase, text }, index) => (
        <Row
          key={phase}
          label={text}
          value={index < stepIndex ? "✓ Done" : index === stepIndex ? "Now" : ""}
          isGood={index < stepIndex}
        />
      ))}
    </Group>
  </>
);

const LastResult = ({ last }: { last: NonNullable<UpdaterStatus["last_result"]> }) => {
  const { title, reason, isFailure } = describeResult(last);
  const at = formatAgo(last.at);

  return (
    <Group title="Last update" note={isFailure ? "Your photos and settings are as they were." : undefined}>
      <Row label={title} detail={reason ? `${asSentence(at)} ${asSentence(reason)}` : asSentence(at)} />
    </Group>
  );
};

interface SoftwareProps {
  status: Status;
  /** Puts the updater's answer into the status, ahead of the next poll. */
  showUpdater: (updater: UpdaterStatus) => void;
}

const Software = ({ status, showUpdater }: SoftwareProps) => {
  const { expectRestart } = useGate();
  const [asked, setAsked] = useState<"check" | "install" | null>(null);
  const [isAsking, setIsAsking] = useState(false);
  const state = readUpdateState(status.updater);
  const updater = status.updater.status;

  if (state.kind === "unavailable" || updater === null) {
    return (
      <>
        <Group>
          <Row label="Version" value={`v${status.version}`} />
        </Group>
        <EmptyState
          title="Updates aren't available right now"
          text="The part of the display that installs them isn't answering. Everything else carries on."
        />
      </>
    );
  }

  const act = async (action: "check" | "install") => {
    setAsked(action);
    try {
      showUpdater(await send<UpdaterStatus>("POST", `/api/update/${action}`, {}, { quiet: true, limitMs: 35_000 }));
    } catch (error) {
      notifyError(toApiError(error));
    } finally {
      setAsked(null);
    }
  };

  const goBack = async () => {
    showUpdater(await send<UpdaterStatus>("POST", "/api/update/revert", {}, { quiet: true, limitMs: 35_000 }));
    expectRestart();
  };

  if (state.kind === "installing") return <Installing stepIndex={state.stepIndex} />;

  const wayBack = findWayBack(updater);
  const isChecking = state.kind === "checking" || asked === "check";

  return (
    <>
      {!updater.data_usable && (
        <Notice tone="danger" title="Updates can't be installed">
          The display can't use its memory card, so it has nowhere to put a new version.
        </Notice>
      )}

      <Group note={explain(state)}>
        <Row label="Version" value={`v${status.version}`} />
        {state.kind === "available" && <Row label="Update available" value={`v${state.version}`} />}
        {updater.checked_at !== "" && <Row label="Last checked" value={formatAgo(updater.checked_at)} />}
      </Group>

      {state.kind === "available" && (
        <Button
          text="Install update"
          busyText="Starting…"
          isBusy={asked === "install"}
          disabled={!updater.data_usable || asked !== null}
          action={() => void act("install")}
        />
      )}
      <Button
        tone="plain"
        text="Check for an update"
        busyText="Checking…"
        isBusy={isChecking}
        disabled={asked !== null}
        action={() => void act("check")}
      />

      {updater.last_result && <LastResult last={updater.last_result} />}

      {wayBack !== null && (
        <Group note="For when something stopped working after an update.">
          <Action text={`Go back to ${wayBack}`} disabled={isChecking} action={() => setIsAsking(true)} />
        </Group>
      )}
      {isAsking && wayBack !== null && (
        <ConfirmDialog
          title={`Go back to ${wayBack}?`}
          text="The display restarts, which takes a minute or two. Your photos and settings are kept."
          confirmText="Go back"
          busyText="Going back…"
          onConfirm={goBack}
          onClose={() => setIsAsking(false)}
        />
      )}
    </>
  );
};

/** The running version, and the way to a newer one or back. */
const SoftwareSettings = () => {
  const status = useStatus();

  return (
    <SettingsSection title="Software">
      <ResourceView
        resource={status}
        errorTitle="Couldn't load the version"
        skeleton={
          <Group>
            <Skeleton rows={3} />
          </Group>
        }
      >
        {(loaded) => (
          <Software
            status={loaded}
            showUpdater={(updater) => {
              status.change((before) => ({ ...before, updater: { status: updater, error: "" } }));
              void status.refresh();
            }}
          />
        )}
      </ResourceView>
    </SettingsSection>
  );
};

export default SoftwareSettings;
