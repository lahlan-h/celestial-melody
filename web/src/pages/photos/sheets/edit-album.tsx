import Note from "../../../components/Note";
import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { navigate } from "../../../router/router";
import { openSheet } from "../../../router/sheets";
import type { SheetProps } from "../../../sheets";
import { useAlbum } from "../albums";
import { useMoveObstacle } from "../moveObstacle";
import NameForm from "../NameForm";
import styles from "./sheets.module.css";

/** An album's name, and the way to its order and to its end. */
const EditAlbum = ({ details }: SheetProps) => {
  const albumId = details.albumId!;
  const { album, rename } = useAlbum(albumId);
  const moveObstacle = useMoveObstacle(albumId);
  const leave = useLeaveSheet();

  return (
    <Sheet title="Edit album">
      <WhenLoaded resource={album} failure="This album couldn't be opened." isPart>
        {({ name, photos }) => (
          <>
            <NameForm
              initialName={name}
              submitText="Save name"
              busyText="Saving…"
              onSubmit={async (chosen) => {
                await rename(chosen);
                leave();
              }}
            />
            <div className={styles.choices}>
              <TextButton
                text="Rearrange photos"
                action={() => navigate("photos", albumId, "rearrange")}
                disabled={photos.length < 2 || moveObstacle !== ""}
              />
              <TextButton text="Delete album" isDanger action={() => openSheet("delete-album", { albumId })} />
            </div>
            {moveObstacle && <Note isSmall>{moveObstacle}</Note>}
          </>
        )}
      </WhenLoaded>
    </Sheet>
  );
};

export default EditAlbum;
