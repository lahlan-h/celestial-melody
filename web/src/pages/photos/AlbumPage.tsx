import { useCallback } from "react";

import { useStatus } from "../../api/status";
import type { Album } from "../../api/types";
import Actions from "../../components/Actions";
import Note from "../../components/Note";
import Placeholder from "../../components/Placeholder";
import PrimaryButton from "../../components/PrimaryButton";
import Sentence from "../../components/Sentence";
import SwitchRow from "../../components/SwitchRow";
import TextButton from "../../components/TextButton";
import WhenLoaded from "../../components/WhenLoaded";
import { findStorageTrouble } from "../../display/storage";
import { navigate } from "../../router/router";
import { openSheet } from "../../router/sheets";
import AddPhotos from "./AddPhotos";
import { MAX_PHOTOS, useAlbum, useAlbums } from "./albums";
import { useMoveObstacle } from "./moveObstacle";
import { addTo } from "./newPhotos";
import PhotoGrid from "./PhotoGrid";
import { describeAlbum, TROUBLE_SENTENCES } from "./sentences";
import UploadLine from "./UploadLine";
import { isUnfinished } from "./upload/queue";
import { useUploadEvents, useUploads } from "./upload/uploads";
import styles from "./AlbumPage.module.css";

const PLACEHOLDER_PHOTOS = 9;

interface AlbumPageProps {
  albumId: string;
  /** Its photos are being put in another order, and there is nothing else to do meanwhile. */
  isRearranging: boolean;
}

/** One album: its photos in order, adding to them, and whether the display goes through it. */
const AlbumPage = ({ albumId, isRearranging }: AlbumPageProps) => {
  const { album, movePhoto } = useAlbum(albumId);
  const { albums, setInRotation } = useAlbums();
  const status = useStatus();
  const uploads = useUploads();
  const moveObstacle = useMoveObstacle(albumId);
  const trouble = findStorageTrouble(status.data?.storage);
  const openPhoto = useCallback((photoId: string) => openSheet("photo", { albumId, photoId }), [albumId]);

  useUploadEvents({
    onAdded: (id, photo) => {
      if (id !== albumId) return;
      album.change((shown) =>
        shown.photos.some((each) => each.id === photo.id) ? shown : { ...shown, photos: [...shown.photos, photo] },
      );
    },
    onFinished: () => {
      void album.refresh();
      void albums.refresh();
      void status.refresh();
    },
  });

  if (album.error?.status === 404) {
    return (
      <>
        <Sentence>This album is gone.</Sentence>
        <Note>It may have been deleted from another phone.</Note>
        <Actions>
          <PrimaryButton text="See all albums" action={() => navigate("photos")} />
        </Actions>
      </>
    );
  }

  const showOnDisplay = async (summary: Album, isOn: boolean) => {
    // It may be refused because the album has been deleted, and the page then says so
    if (!(await setInRotation(summary, isOn))) void album.refresh();
  };

  const addPhotos = (files: readonly File[]) => {
    void addTo(albumId, files);
    openSheet("adding", { albumId });
  };

  return (
    <>
      {!isRearranging && (
        <button type="button" className={styles.back} data-line onClick={() => navigate("photos")}>
          ‹ All albums
        </button>
      )}
      <WhenLoaded
        resource={album}
        failure="This album couldn't be opened."
        placeholder={
          <div className={styles.placeholders}>
            {Array.from({ length: PLACEHOLDER_PHOTOS }, (_, photo) => (
              <Placeholder key={photo} kind="picture" shape="1 / 1" />
            ))}
          </div>
        }
      >
        {({ photos, ...loaded }) => {
          // The list of albums shows a change of this one first
          const summary: Album = albums.data?.find(({ id }) => id === albumId) ?? loaded;
          const own = uploads.filter((upload) => upload.albumId === albumId);

          return (
            <>
              {isRearranging ? (
                <>
                  <Sentence>Hold a photo, then drag it to its new place.</Sentence>
                  {moveObstacle && <Note isWarning>{moveObstacle}</Note>}
                  <Actions>
                    <PrimaryButton text="Done" action={() => navigate("photos", albumId)} />
                  </Actions>
                </>
              ) : (
                <>
                  <Sentence>{describeAlbum(summary.name, photos.length, summary.in_rotation)}</Sentence>
                  {trouble && <Note isWarning>{TROUBLE_SENTENCES[trouble]}</Note>}
                  <Actions>
                    <AddPhotos onChosen={addPhotos} disabled={trouble !== null || photos.length >= MAX_PHOTOS} />
                    <TextButton
                      text="Edit album"
                      action={() => openSheet("edit-album", { albumId })}
                      disabled={trouble === "read-only"}
                    />
                  </Actions>
                  <UploadLine album={summary} uploads={own} />
                  <div className={styles.choice}>
                    <SwitchRow
                      name="Show on the display"
                      isOn={summary.in_rotation}
                      setIsOn={(isOn) => void showOnDisplay(summary, isOn)}
                      disabled={trouble === "read-only"}
                    />
                  </div>
                </>
              )}
              {photos.length === 0 && !own.some(isUnfinished) ? (
                <Note>Photos you add show up here, in the order the display plays them.</Note>
              ) : (
                <PhotoGrid
                  photos={photos}
                  uploads={own}
                  canMove={isRearranging && moveObstacle === ""}
                  onMove={movePhoto}
                  onOpen={openPhoto}
                />
              )}
            </>
          );
        }}
      </WhenLoaded>
    </>
  );
};

export default AlbumPage;
