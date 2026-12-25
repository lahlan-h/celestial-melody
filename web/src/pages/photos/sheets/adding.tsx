import { useEffect, useState } from "react";

import { send, toApiError } from "../../../api/client";
import { useDisplayActions } from "../../../api/display";
import type { Album } from "../../../api/types";
import Actions from "../../../components/Actions";
import Note from "../../../components/Note";
import PrimaryButton from "../../../components/PrimaryButton";
import Problem from "../../../components/Problem";
import SelectField from "../../../components/SelectField";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { formatCount } from "../../../display/format";
import { navigate } from "../../../router/router";
import { openSheet } from "../../../router/sheets";
import type { SheetProps } from "../../../sheets";
import { toAlbumPath, useAlbums } from "../albums";
import { addTo, useNewPhotos } from "../newPhotos";
import NewPhoto from "../NewPhoto";
import { countSettled, isUnfinished, type Upload } from "../upload/queue";
import { uploads as queue, useLastAdded, useUploads } from "../upload/uploads";
import styles from "./adding.module.css";

/** Photos on their way to an album. Those chosen outside an album are first asked where they belong. */
const Adding = ({ details }: SheetProps) => {
  const { waiting, albumId } = useNewPhotos();
  if (details.albumId === undefined && waiting.length > 0) return <ChooseAlbum files={waiting} lastAlbumId={albumId} />;
  return <Progress albumId={details.albumId ?? albumId} />;
};

const NEW_ALBUM = "new";

interface ChooseAlbumProps {
  files: readonly File[];
  lastAlbumId: string | null;
}

const ChooseAlbum = ({ files, lastAlbumId }: ChooseAlbumProps) => {
  const { albums } = useAlbums();
  const [chosenId, setChosenId] = useState(lastAlbumId);
  const makeAlbum = () => openSheet("new-album", { purpose: "adding" });
  const count = formatCount(files.length, "photo");

  return (
    <Sheet title="Choose an album" exit="cancel">
      <WhenLoaded resource={albums} failure="Your albums couldn't be loaded." isPart>
        {(all) => {
          const find = (matches: (album: Album) => boolean) => all.find(matches);
          const album = find(({ id }) => id === chosenId) ?? find(({ in_rotation }) => in_rotation) ?? all[0];
          if (!album) return <PrimaryButton text="Make an album for them" action={makeAlbum} />;

          return (
            <>
              <SelectField
                label="To"
                choices={[...all.map(({ id, name }) => ({ value: id, name })), { value: NEW_ALBUM, name: "A new album" }]}
                value={album.id}
                setValue={(id) => (id === NEW_ALBUM ? makeAlbum() : setChosenId(id))}
              />
              <PrimaryButton text={`Add ${count}`} action={() => void addTo(album.id, files)} />
            </>
          );
        }}
      </WhenLoaded>
    </Sheet>
  );
};

const Progress = ({ albumId }: { albumId: string | null }) => {
  const { albums } = useAlbums();
  const uploads = useUploads();
  const lastAdded = useLastAdded();
  const last = useNewPhotos();
  const leave = useLeaveSheet();

  const isChecking = albumId !== null && last.checking.includes(albumId);
  const skippedCount = last.albumId === albumId ? last.skipped : 0;
  const areAllSkipped = skippedCount > 0 && last.taken === 0;
  // Those that arrived before are not what was asked for now
  const own = (areAllSkipped || isChecking ? uploads : [...lastAdded, ...uploads]).filter((upload) => upload.albumId === albumId);
  const failed = own.filter(({ state }) => state === "failed");
  const addedCount = own.filter(({ state }) => state === "added").length;
  const isUnderWay = own.some(isUnfinished);
  const isBusy = isUnderWay || isChecking;
  const canRetry = failed.some((upload) => upload.canRetry);
  const name = albums.data?.find(({ id }) => id === albumId)?.name ?? "the album";

  // The browser remembers this sheet when the page is loaded again, and not the photos
  const isOver = own.length === 0 && skippedCount === 0 && !isChecking;
  useEffect(() => {
    if (isOver) leave();
  });

  const drop = () => {
    queue.cancel(albumId!);
    leave();
  };

  return (
    <Sheet title={isBusy ? "Adding photos" : toResultTitle(addedCount)} doneText={isBusy ? "Close" : "Done"}>
      {(isBusy || addedCount > 0) && (
        <p className={styles.progress} aria-live="polite">
          {isUnderWay
            ? describeProgress(own)
            : isChecking
              ? `Checking which of them ${name} has already…`
              : `${formatCount(addedCount, "photo")} added to ${name}.`}
        </p>
      )}
      {skippedCount > 0 && (
        <Note isSmall>
          {areAllSkipped ? `${name} has these photos already.` : `${name} had ${skippedCount} of them already.`}
        </Note>
      )}
      <ul className={styles.photos}>
        {own.map(
          ({ id, jpeg, state }) => jpeg && state !== "failed" && <NewPhoto key={id} jpeg={jpeg} state={state} />,
        )}
      </ul>
      <Failures failed={failed} />
      {isUnderWay && <TextButton text="Stop adding" isDanger action={drop} />}
      {!isBusy && failed.length > 0 && (
        <Actions>
          {canRetry && <PrimaryButton text="Try again" action={() => queue.retry(albumId!)} />}
          <TextButton text={failed.length === 1 ? "Leave it out" : "Leave them out"} action={drop} />
        </Actions>
      )}
      {!isBusy && !canRetry && addedCount > 0 && <ShowThem albumId={albumId!} />}
    </Sheet>
  );
};

const toResultTitle = (addedCount: number) => (addedCount > 0 ? "Photos added" : "No photos added");

const describeProgress = (uploads: readonly Upload[]): string => {
  const isIn = (state: Upload["state"]) => uploads.some((upload) => upload.state === state);
  if (isIn("held")) return "Waiting for the display to answer. They go on by themselves.";
  if (!isIn("preparing") && !isIn("sending") && !isIn("added")) return "They go once another album's photos are there.";
  // The page cannot carry on once it is closed itself
  return `${countSettled(uploads) + 1} of ${uploads.length}. You can close this; it carries on while the page is open.`;
};

const Failures = ({ failed }: { failed: readonly Upload[] }) => (
  <>
    {/* What is wrong with a photo itself is said of each; what one button tries again is only counted */}
    {failed
      .filter(({ canRetry }) => !canRetry)
      .map(({ id, number, file, reason }) => (
        <Failure key={id} what={`Photo ${number}, ${file.name}`} reason={reason} />
      ))}
    {countByReason(failed.filter(({ canRetry }) => canRetry)).map(([reason, count]) => (
      <Failure key={reason} what={formatCount(count, "photo")} reason={reason} />
    ))}
  </>
);

const Failure = ({ what, reason }: { what: string; reason: string }) => (
  <p className={styles.failure}>
    <strong>{what}</strong> <span className={styles.reason}>{reason}</span>
  </p>
);

const countByReason = (failed: readonly Upload[]): [reason: string, count: number][] => {
  const counts = new Map<string, number>();
  for (const { reason } of failed) counts.set(reason, (counts.get(reason) ?? 0) + 1);
  return [...counts];
};

/** The way from having added photos to seeing them: their album is chosen and the display shows photos. */
const ShowThem = ({ albumId }: { albumId: string }) => {
  const { showChange } = useAlbums();
  const { showLayout } = useDisplayActions();
  const [isBusy, setIsBusy] = useState(false);
  const [failure, setFailure] = useState("");

  const show = async () => {
    setIsBusy(true);
    setFailure("");
    try {
      await send("PATCH", toAlbumPath(albumId), { in_rotation: true });
      showChange(albumId, { in_rotation: true });
      await showLayout("photos");
      navigate("home");
    } catch (error) {
      setFailure(toApiError(error).message);
      setIsBusy(false);
    }
  };

  return (
    <>
      <Problem text={failure} />
      <Actions>
        <PrimaryButton text="See them on the display" action={() => void show()} isBusy={isBusy} />
      </Actions>
    </>
  );
};

export default Adding;
