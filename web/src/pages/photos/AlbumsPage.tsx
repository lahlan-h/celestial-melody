import { useStatus } from "../../api/status";
import type { Status } from "../../api/types";
import Actions from "../../components/Actions";
import Note from "../../components/Note";
import Placeholder from "../../components/Placeholder";
import Sentence from "../../components/Sentence";
import TextButton from "../../components/TextButton";
import WhenLoaded from "../../components/WhenLoaded";
import { findStorageTrouble } from "../../display/storage";
import { openSheet } from "../../router/sheets";
import AddPhotos from "./AddPhotos";
import AlbumRow from "./AlbumRow";
import { useAlbums } from "./albums";
import { keepWaiting } from "./newPhotos";
import { describeAlbums, TROUBLE_SENTENCES } from "./sentences";
import { estimateRoom } from "./storage";
import UploadLine from "./UploadLine";
import { useUploadEvents, useUploads } from "./upload/uploads";
import styles from "./AlbumsPage.module.css";

const PLACEHOLDER_ALBUMS = 4;

/** Every album, and whether the display goes through it. */
const AlbumsPage = () => {
  const { albums, setInRotation } = useAlbums();
  const status = useStatus();
  const uploads = useUploads();
  const trouble = findStorageTrouble(status.data?.storage);

  useUploadEvents({
    onAdded: (albumId, photo) =>
      albums.change((all) =>
        all.map((album) =>
          album.id === albumId
            ? { ...album, photo_count: album.photo_count + 1, cover_photo_id: album.cover_photo_id ?? photo.id }
            : album,
        ),
      ),
    onFinished: () => {
      void albums.refresh();
      void status.refresh();
    },
  });

  const chooseAlbum = (files: readonly File[]) => {
    keepWaiting(files);
    openSheet("adding");
    if (albums.data?.length === 0) openSheet("new-album", { purpose: "adding" });
  };

  return (
    <WhenLoaded
      resource={albums}
      failure="Your albums couldn't be loaded."
      placeholder={<Placeholder kind="rows" count={PLACEHOLDER_ALBUMS} />}
    >
      {(all) => (
        <>
          <Sentence>
            {trouble ? TROUBLE_SENTENCES[trouble] : describeAlbums(all, status.data?.display.showing === "photos")}
          </Sentence>
          {trouble && all.some((album) => album.photo_count > 0) && <Note>The photos already on it keep playing.</Note>}
          {trouble === "read-only" && <TextButton text="Mend the memory card" action={() => openSheet("mend-card")} />}
          <Actions>
            <AddPhotos onChosen={chooseAlbum} disabled={trouble !== null} />
            <TextButton text="New album" action={() => openSheet("new-album")} disabled={trouble === "read-only"} />
          </Actions>
          {all.map((album) => (
            <UploadLine key={album.id} album={album} uploads={uploads} />
          ))}
          {all.length === 0 ? (
            <Note>
              They go into an album, like Summer or Family. Your phone makes them small before sending, so it's quick.
            </Note>
          ) : (
            <ul className={styles.albums}>
              {all.map((album) => (
                <AlbumRow
                  key={album.id}
                  album={album}
                  setInRotation={(isInRotation) => void setInRotation(album, isInRotation)}
                  disabled={trouble === "read-only"}
                />
              ))}
            </ul>
          )}
          {trouble === null && all.length > 0 && status.data && <Room storage={status.data.storage} />}
        </>
      )}
    </WhenLoaded>
  );
};

const Room = ({ storage }: { storage: Status["storage"] }) => {
  const room = estimateRoom(storage);
  return room !== null && <Note isSmall>Room for about {room.toLocaleString("en")} more.</Note>;
};

export default AlbumsPage;
