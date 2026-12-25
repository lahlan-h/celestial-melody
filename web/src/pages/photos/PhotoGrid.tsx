import { memo } from "react";
import { createPortal } from "react-dom";

import type { Photo } from "../../api/types";
import { placeWhileMoving } from "./order";
import { isUnfinished, type Upload } from "./upload/queue";
import { useDragOrder } from "./useDragOrder";
import styles from "./PhotoGrid.module.css";

interface PhotoGridProps {
  photos: readonly Photo[];
  /** The photos on their way to this album, which already have their places. */
  uploads: readonly Upload[];
  canMove: boolean;
  onMove: (from: number, to: number) => void;
  onOpen: (photoId: string) => void;
}

const UPLOAD_WORDS: Record<Upload["state"], string> = {
  waiting: "Waiting",
  preparing: "Preparing…",
  sending: "Sending…",
  held: "Held up",
  added: "",
  failed: "",
};

const thumbnail = (photoId: string) => `/api/photos/${photoId}/thumb`;

/** An album's photos in their order. A tap opens one, and holding one moves it. */
const PhotoGrid = ({ photos, uploads, canMove, onMove, onOpen }: PhotoGridProps) => {
  const { grid, ghost, drag } = useDragOrder({ count: photos.length, isEnabled: canMove, onMove });
  const held = drag && photos[drag.from];

  return (
    <>
      <ul ref={grid} className={styles.grid} data-dragging={drag !== null}>
        {photos.map((photo, index) => (
          <PhotoTile
            key={photo.id}
            photoId={photo.id}
            label={`Photo ${index + 1} of ${photos.length}`}
            place={drag ? placeWhileMoving(index, drag.from, drag.to) : index}
            isHeld={drag?.from === index}
            onOpen={onOpen}
          />
        ))}
        {uploads.filter(isUnfinished).map(({ id, state }) => (
          <li key={id} className={styles.upload} style={{ order: photos.length }}>
            {UPLOAD_WORDS[state]}
          </li>
        ))}
      </ul>
      {/* Outside the page, or the dial would lie over it */}
      {held && createPortal(<img ref={ghost} className={styles.ghost} src={thumbnail(held.id)} alt="" />, document.body)}
    </>
  );
};

interface PhotoTileProps {
  photoId: string;
  label: string;
  place: number;
  isHeld: boolean;
  onOpen: (photoId: string) => void;
}

// Kept from drawing again unless it changes: an album has up to 500 of them. While one is dragged the others
// change places by CSS alone, because a touch ends when the element it began on is moved in the document.
const PhotoTile = memo(({ photoId, label, place, isHeld, onOpen }: PhotoTileProps) => (
  <li className={isHeld ? styles.held : undefined} style={{ order: place }}>
    <button type="button" className={styles.photo} aria-label={label} data-photo onClick={() => onOpen(photoId)}>
      <img src={thumbnail(photoId)} alt="" width={192} height={192} loading="lazy" decoding="async" draggable={false} />
    </button>
  </li>
));

export default PhotoGrid;
