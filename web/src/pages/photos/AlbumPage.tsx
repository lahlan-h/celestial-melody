import { useCallback, useRef, useState } from "react";

import { send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { Album } from "../../api/types";
import Action from "../../components/Action";
import Button from "../../components/Button";
import ConfirmDialog from "../../components/ConfirmDialog";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import Notice from "../../components/Notice";
import Page from "../../components/Page";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import Skeleton from "../../components/Skeleton";
import { notify, notifyError } from "../../components/Toasts";
import Toggle from "../../components/Toggle";
import { formatCount } from "../../display/format";
import { navigate, toHref } from "../../router/router";
import AddPhotos from "./AddPhotos";
import { MAX_PHOTOS, useAlbum, useAlbums } from "./albums";
import NameDialog from "./NameDialog";
import { moveItem } from "./order";
import PhotoDialog from "./PhotoDialog";
import PhotoGrid from "./PhotoGrid";
import { findStorageTrouble } from "./storage";
import StorageNotice from "./StorageNotice";
import UploadPanel from "./UploadPanel";
import { isUnfinished } from "./upload/queue";
import { uploads as queue, useUploadEvents, useUploads } from "./upload/uploads";
import gridStyles from "./PhotoGrid.module.css";

const SKELETON_PHOTOS = 12;
const BACK = { text: "Photos", href: toHref("photos") };

type OpenDialog = { type: "photo" | "remove"; photoId: string } | { type: "rename" | "delete" };

/** One album: its photos in order, adding to them, and the album's own settings. */
const AlbumPage = ({ albumId }: { albumId: string }) => {
  const album = useAlbum(albumId);
  const { albums, showChange, setInRotation } = useAlbums();
  const status = useStatus();
  const allUploads = useUploads();
  const [dialog, setDialog] = useState<OpenDialog | null>(null);
  const openPhoto = useCallback((photoId: string) => setDialog({ type: "photo", photoId }), []);
  const lastOrderSave = useRef(Promise.resolve());

  const uploads = allUploads.filter((upload) => upload.albumId === albumId);
  const isAdding = uploads.some(isUnfinished);
  const trouble = findStorageTrouble(status.data?.storage);
  // The list of albums is asked for as well, and known sooner when the owner comes from there
  const summary: Album | undefined = albums.data?.find(({ id }) => id === albumId) ?? album.data;

  const refresh = () => {
    void album.refresh();
    void albums.refresh();
    void status.refresh();
  };

  useUploadEvents({
    onAdded: (id, photo) => {
      if (id !== albumId) return;
      album.change((shown) =>
        shown.photos.some((each) => each.id === photo.id) ? shown : { ...shown, photos: [...shown.photos, photo] },
      );
    },
    onFinished: refresh,
  });

  const movePhoto = (from: number, to: number) => {
    if (!album.data) return;
    const photos = moveItem(album.data.photos, from, to);
    const undo = album.change((shown) => ({ ...shown, photos }));
    // One after the other: two quick moves could otherwise arrive the wrong way round
    lastOrderSave.current = lastOrderSave.current.then(async () => {
      try {
        await send("PUT", `/api/albums/${albumId}/order`, { photo_ids: photos.map(({ id }) => id) });
        void albums.refresh();
      } catch (error) {
        undo();
        void album.refresh();
        notifyError(toApiError(error));
      }
    });
  };

  const removePhoto = async (photoId: string) => {
    try {
      await send("DELETE", `/api/albums/${albumId}/photos/${photoId}`);
    } catch (error) {
      void album.refresh();
      throw error;
    }
    queue.forget(photoId);
    album.change((shown) => ({ ...shown, photos: shown.photos.filter(({ id }) => id !== photoId) }));
    void albums.refresh();
    void status.refresh();
  };

  const rename = async (name: string) => {
    await send("PATCH", `/api/albums/${albumId}`, { name });
    showChange(albumId, { name });
    album.change((shown) => ({ ...shown, name }));
  };

  const deleteAlbum = async (name: string) => {
    await send("DELETE", `/api/albums/${albumId}`);
    queue.cancel(albumId);
    albums.change((all) => all.filter(({ id }) => id !== albumId));
    void status.refresh();
    notify(`Deleted ${name}`);
    navigate("photos");
  };

  if (album.error?.status === 404) {
    return (
      <Page>
        <Heading title="Album" back={BACK} />
        <EmptyState title="This album is gone" text="It may have been deleted from another phone.">
          <Button text="See all albums" action={() => navigate("photos")} />
        </EmptyState>
      </Page>
    );
  }

  const describeMoveObstacle = () => {
    if (trouble === "read-only") return "The order can't be saved while the memory card can't be written to.";
    return isAdding ? "The order can be changed once the new photos are all there." : "";
  };
  const moveObstacle = describeMoveObstacle();
  const openPhotoPlace =
    dialog?.type === "photo" ? (album.data?.photos.findIndex(({ id }) => id === dialog.photoId) ?? -1) : -1;

  return (
    <Page isWide>
      <Heading
        title={summary?.name ?? "Album"}
        blurb={album.data?.photos.length ? formatCount(album.data.photos.length, "photo") : undefined}
        back={BACK}
      />
      <StorageNotice trouble={trouble} />
      <ResourceView
        resource={album}
        errorTitle="Couldn't open this album"
        skeleton={
          <div className={gridStyles.grid}>
            {Array.from({ length: SKELETON_PHOTOS }, (_, photo) => (
              <Skeleton key={photo} shape="1 / 1" />
            ))}
          </div>
        }
      >
        {({ photos }) => {
          const isFull = photos.length >= MAX_PHOTOS;
          const isEmpty = photos.length === 0 && !isAdding;
          const addPhotos = <AddPhotos albumId={albumId} disabled={isFull || trouble !== null} />;

          return (
            <>
              {isFull && (
                <Notice tone="info" title="This album is full">
                  An album holds {MAX_PHOTOS} photos. Remove some, or make another album.
                </Notice>
              )}
              {!isEmpty && addPhotos}
              <UploadPanel albumId={albumId} uploads={uploads} />
              {isEmpty ? (
                <EmptyState title="No photos yet" text="Add some from your phone, as many at once as you like.">
                  {addPhotos}
                </EmptyState>
              ) : (
                <PhotoGrid
                  photos={photos}
                  uploads={uploads}
                  canMove={moveObstacle === ""}
                  onMove={movePhoto}
                  onOpen={openPhoto}
                />
              )}
              {photos.length > 1 && (
                <p className={gridStyles.hint}>
                  {moveObstacle || "Hold a photo and drag it to change the order, or tap it to choose its place."}
                </p>
              )}
              {summary && (
                <Group title="Album" note="The slideshow goes through the albums that are switched on.">
                  <Row label="In rotation">
                    <Toggle
                      label="In rotation"
                      isOn={summary.in_rotation}
                      setIsOn={(isOn) => void setInRotation(summary, isOn)}
                    />
                  </Row>
                  <Action text="Rename album" action={() => setDialog({ type: "rename" })} />
                  <Action text="Delete album" isDestructive action={() => setDialog({ type: "delete" })} />
                </Group>
              )}
            </>
          );
        }}
      </ResourceView>

      {dialog?.type === "photo" && openPhotoPlace >= 0 && (
        <PhotoDialog
          photoId={dialog.photoId}
          place={openPhotoPlace}
          count={album.data!.photos.length}
          moveObstacle={moveObstacle}
          onMove={movePhoto}
          onRemove={() => setDialog({ type: "remove", photoId: dialog.photoId })}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog?.type === "remove" && (
        <ConfirmDialog
          title="Remove this photo?"
          text="It is deleted from the display. The one on your phone stays."
          confirmText="Remove"
          busyText="Removing…"
          isDestructive
          onConfirm={() => removePhoto(dialog.photoId)}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog?.type === "rename" && summary && (
        <NameDialog
          title="Rename album"
          initialName={summary.name}
          submitText="Rename"
          busyText="Renaming…"
          onSubmit={rename}
          onClose={() => setDialog(null)}
        />
      )}
      {dialog?.type === "delete" && summary && (
        <ConfirmDialog
          title={`Delete ${summary.name}?`}
          text={describeDeletion(summary.photo_count)}
          confirmText="Delete"
          busyText="Deleting…"
          isDestructive
          onConfirm={() => deleteAlbum(summary.name)}
          onClose={() => setDialog(null)}
        />
      )}
    </Page>
  );
};

const describeDeletion = (photoCount: number): string => {
  if (photoCount === 0) return "There are no photos in it.";
  const its = photoCount === 1 ? "Its photo is" : `Its ${photoCount} photos are`;
  return `${its} deleted from the display too. The ones on your phone stay.`;
};

export default AlbumPage;
