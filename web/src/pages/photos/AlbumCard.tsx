import type { Album } from "../../api/types";
import Toggle from "../../components/Toggle";
import { formatCount } from "../../display/format";
import { toHref } from "../../router/router";
import styles from "./AlbumCard.module.css";

interface AlbumCardProps {
  album: Album;
  setInRotation: (isInRotation: boolean) => void;
}

/** An album's cover and name, which open it, and whether the slideshow goes through it. */
const AlbumCard = ({ album, setInRotation }: AlbumCardProps) => (
  <div className={styles.card}>
    <a className={styles.link} href={toHref("photos", album.id)}>
      {album.cover_photo_id === null ? (
        <span className={`${styles.cover} ${styles.empty}`}>No photos yet</span>
      ) : (
        <img
          className={styles.cover}
          src={`/api/photos/${album.cover_photo_id}/thumb`}
          alt=""
          loading="lazy"
          decoding="async"
        />
      )}
      <span className={styles.name}>{album.name}</span>
      <span className={styles.count}>{formatCount(album.photo_count, "photo")}</span>
    </a>
    <div className={styles.foot}>
      <span>In rotation</span>
      <Toggle label={`${album.name} in rotation`} isOn={album.in_rotation} setIsOn={setInRotation} />
    </div>
  </div>
);

export default AlbumCard;
