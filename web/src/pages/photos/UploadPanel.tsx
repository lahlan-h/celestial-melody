import Action from "../../components/Action";
import Group from "../../components/Group";
import Progress from "../../components/Progress";
import Row from "../../components/Row";
import { formatCount } from "../../display/format";
import { isUnfinished, type Upload } from "./upload/queue";
import { uploads as queue } from "./upload/uploads";

interface UploadPanelProps {
  albumId: string;
  /** Said in the caption, where the page is not about one album. */
  albumName?: string;
  /** Every photo on its way, to whichever album. */
  uploads: readonly Upload[];
}

/** How far an album's new photos are, and which could not be added and why. Nothing when there are none. */
const UploadPanel = ({ albumId, albumName, uploads }: UploadPanelProps) => {
  const own = uploads.filter((upload) => upload.albumId === albumId);
  const failed = own.filter(({ state }) => state === "failed");
  const isBusy = own.some(isUnfinished);
  if (own.length === 0) return null;

  const title = isBusy ? "Adding photos" : "Photos not added";

  return (
    <Group
      title={albumName ? `${title} to ${albumName}` : title}
      note={isBusy ? "Keep this page open until they are all there. You can look around the dashboard." : undefined}
    >
      {isBusy && <Progress label={describeProgress(own)} done={countSettled(own) / own.length} />}
      {/* What is wrong with a photo itself is said of each; what one button tries again is only counted */}
      {failed
        .filter(({ canRetry }) => !canRetry)
        .map(({ id, number, file, reason }) => (
          <Row key={id} label={`Photo ${number} · ${file.name}`} detail={reason} />
        ))}
      {countByReason(failed.filter(({ canRetry }) => canRetry)).map(([reason, count]) => (
        <Row key={reason} label={formatCount(count, "photo")} detail={reason} />
      ))}
      {failed.some(({ canRetry }) => canRetry) && (
        <Action text="Try again" action={() => queue.retry(albumId)} />
      )}
      {isBusy ? (
        <Action text="Stop adding" isDestructive action={() => queue.cancel(albumId)} />
      ) : (
        <Action text="Dismiss" action={() => queue.cancel(albumId)} />
      )}
    </Group>
  );
};

const countSettled = (uploads: readonly Upload[]) => uploads.filter((upload) => !isUnfinished(upload)).length;

const describeProgress = (uploads: readonly Upload[]): string => {
  const isIn = (state: Upload["state"]) => uploads.some((upload) => upload.state === state);
  if (isIn("held")) return "Waiting for the display to answer";
  if (!isIn("preparing") && !isIn("sending") && !isIn("added")) return "Waiting for another album's photos";
  return `Adding photo ${Math.min(countSettled(uploads) + 1, uploads.length)} of ${uploads.length}`;
};

const countByReason = (failed: readonly Upload[]): [reason: string, count: number][] => {
  const counts = new Map<string, number>();
  for (const { reason } of failed) counts.set(reason, (counts.get(reason) ?? 0) + 1);
  return [...counts];
};

export default UploadPanel;
