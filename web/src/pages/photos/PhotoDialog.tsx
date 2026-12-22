import Action from "../../components/Action";
import Button from "../../components/Button";
import Dialog from "../../components/Dialog";
import Group from "../../components/Group";
import Slider from "../../components/Slider";
import styles from "./PhotoDialog.module.css";

interface PhotoDialogProps {
  photoId: string;
  /** Its place in the album, from 0. */
  place: number;
  count: number;
  /** Why the order cannot be changed now, or empty. */
  moveObstacle: string;
  onMove: (from: number, to: number) => void;
  onRemove: () => void;
  onClose: () => void;
}

/** One photo as large as the phone allows, and what can be done with it. */
const PhotoDialog = ({ photoId, place, count, moveObstacle, onMove, onRemove, onClose }: PhotoDialogProps) => {
  const canMove = moveObstacle === "";

  return (
    <Dialog title={`Photo ${place + 1} of ${count}`} onClose={onClose}>
      <img
        className={styles.photo}
        src={`/api/photos/${photoId}/image`}
        alt={`Photo ${place + 1}`}
      />
      {count > 1 && (
        <Group note={moveObstacle || undefined}>
          <Slider
            label="Place in the album"
            min={1}
            max={count}
            value={place + 1}
            setValue={(chosen) => onMove(place, chosen - 1)}
            format={(chosen) => `${chosen} of ${count}`}
            disabled={!canMove}
          />
          <div className={styles.steps}>
            <Button
              tone="plain"
              text="Earlier"
              action={() => onMove(place, place - 1)}
              disabled={!canMove || place === 0}
            />
            <Button
              tone="plain"
              text="Later"
              action={() => onMove(place, place + 1)}
              disabled={!canMove || place === count - 1}
            />
          </div>
        </Group>
      )}
      <Group>
        <Action text="Remove photo" isDestructive action={onRemove} />
      </Group>
      <Button text="Done" action={onClose} />
    </Dialog>
  );
};

export default PhotoDialog;
