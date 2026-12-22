import Notice from "../../components/Notice";
import type { StorageTrouble } from "./storage";

/** Explains why photos cannot be added, for as long as they cannot. */
const StorageNotice = ({ trouble }: { trouble: StorageTrouble }) => {
  if (trouble === "read-only") {
    return (
      <Notice tone="danger" title="Nothing can be saved">
        The display can't write to its memory card, so photos and albums can't be changed for now. The
        photos already on it keep playing.
      </Notice>
    );
  }
  if (trouble === "full") {
    return (
      <Notice tone="warning" title="The memory card is full">
        The display keeps the last 200 MB free so that it can update itself. To add photos, first remove some you no
        longer want. The photos already on it keep playing.
      </Notice>
    );
  }
  return null;
};

export default StorageNotice;
