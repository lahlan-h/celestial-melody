import type { Album } from "../../api/types";
import StarButton from "../../components/StarButton";
import { formatCount } from "../../display/format";
import { navigate } from "../../router/router";
import styles from "./AlbumRow.module.css";

interface AlbumRowProps {
  album: Album;
  setInRotation: (isInRotation: boolean) => void;
  /** Nothing can be saved. */
  disabled: boolean;
}

/** An album's cover and name, which open it, and whether the display goes through it. */
const AlbumRow = ({ album, setInRotation, disabled }: AlbumRowProps) => (
  <li className={styles.row} data-line>
    <button type="button" className={styles.open} onClick={() => navigate("photos", album.id)}>
      {album.cover_photo_id === null ? (
        <span className={styles.cover} />
      ) : (
        <img
          className={styles.cover}
          src={`/api/photos/${album.cover_photo_id}/thumb`}
          alt=""
          loading="lazy"
          decoding="async"
        />
      )}
      <span className={styles.words}>
        <span className={styles.name}>{album.name}</span>
        <span className={styles.count}>{formatCount(album.photo_count, "photo")}</span>
      </span>
    </button>
    <StarButton
      star="above"
      text={album.in_rotation ? "Chosen" : "Choose"}
      label={`Show ${album.name} on the display`}
      isChosen={album.in_rotation}
      action={() => setInRotation(!album.in_rotation)}
      disabled={disabled}
    />
  </li>
);

export default AlbumRow;
