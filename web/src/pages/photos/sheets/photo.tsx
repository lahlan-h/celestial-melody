import { useStatus } from "../../../api/status";
import Note from "../../../components/Note";
import Sheet from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { findStorageTrouble } from "../../../display/storage";
import { openSheet } from "../../../router/sheets";
import type { SheetProps } from "../../../sheets";
import { useAlbum } from "../albums";
import { useMoveObstacle } from "../moveObstacle";
import styles from "./sheets.module.css";

/** One photo as large as the phone allows, and what can be done with it. */
const Photo = ({ details }: SheetProps) => {
  const albumId = details.albumId!;
  const photoId = details.photoId!;
  const { album, movePhoto } = useAlbum(albumId);
  const moveObstacle = useMoveObstacle(albumId);
  const isReadOnly = findStorageTrouble(useStatus().data?.storage) === "read-only";
  const canMove = moveObstacle === "";
  const place = album.data?.photos.findIndex(({ id }) => id === photoId) ?? -1;
  const count = album.data?.photos.length ?? 0;

  return (
    <Sheet title={place < 0 ? "Photo" : `Photo ${place + 1} of ${count}`}>
      <WhenLoaded resource={album} failure="This photo couldn't be opened." isPart>
        {() =>
          place < 0 ? (
            <Note>This photo is no longer in the album.</Note>
          ) : (
            <>
              <img className={styles.photo} src={`/api/photos/${photoId}/image`} alt={`Photo ${place + 1}`} />
              <div className={styles.choices}>
                <TextButton
                  text="Move earlier"
                  action={() => movePhoto(place, place - 1)}
                  disabled={!canMove || place === 0}
                />
                <TextButton
                  text="Move later"
                  action={() => movePhoto(place, place + 1)}
                  disabled={!canMove || place === count - 1}
                />
                <TextButton
                  text="Remove"
                  isDanger
                  action={() => openSheet("remove-photo", { albumId, photoId })}
                  disabled={isReadOnly}
                />
              </div>
              {!canMove && <Note isSmall>{moveObstacle}</Note>}
            </>
          )
        }
      </WhenLoaded>
    </Sheet>
  );
};

export default Photo;
