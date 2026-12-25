import { useStatus } from "../../../api/status";
import Actions from "../../../components/Actions";
import Note from "../../../components/Note";
import Placeholder from "../../../components/Placeholder";
import PrimaryButton from "../../../components/PrimaryButton";
import Sheet from "../../../components/Sheet";
import StarButton from "../../../components/StarButton";
import TextButton from "../../../components/TextButton";
import WhenLoaded from "../../../components/WhenLoaded";
import { findStorageTrouble } from "../../../display/storage";
import { navigate } from "../../../router/router";
import { openSheet } from "../../../router/sheets";
import { useAlbums } from "../albums";
import { TROUBLE_SENTENCES } from "../sentences";
import styles from "./sheets.module.css";

const PLACEHOLDER_ALBUMS = 3;

/** Which albums the display goes through, for choosing them from another page. */
const Albums = () => {
  const { albums, setInRotation } = useAlbums();
  const isReadOnly = findStorageTrouble(useStatus().data?.storage) === "read-only";

  return (
    <Sheet title="Photos from">
      <WhenLoaded
        resource={albums}
        failure="Your albums couldn't be loaded."
        placeholder={<Placeholder kind="rows" count={PLACEHOLDER_ALBUMS} />}
        isPart
      >
        {(all) =>
          all.length === 0 ? (
            <>
              <Note>You have no albums yet.</Note>
              <Actions>
                <PrimaryButton text="Go to Photos" action={() => navigate("photos")} />
              </Actions>
            </>
          ) : (
            <>
              <div className={styles.albums}>
                {all.map((album) => (
                  <StarButton
                    key={album.id}
                    star="beside"
                    text={album.name}
                    isChosen={album.in_rotation}
                    action={() => void setInRotation(album, !album.in_rotation)}
                    disabled={isReadOnly}
                  />
                ))}
              </div>
              <Note isSmall isWarning={isReadOnly}>
                {isReadOnly
                  ? TROUBLE_SENTENCES["read-only"]
                  : "The display takes turns through every album with a star."}
              </Note>
              <TextButton text="Speed, order and text" action={() => openSheet("photo-settings")} />
            </>
          )
        }
      </WhenLoaded>
    </Sheet>
  );
};

export default Albums;
