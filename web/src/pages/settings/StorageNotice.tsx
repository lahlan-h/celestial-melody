import { useStatus } from "../../api/status";
import Notice from "../../components/Notice";

/** Warns that a change made here will not last, while the memory card cannot be written to. */
const StorageNotice = () =>
  useStatus().data?.storage.read_only ? (
    <Notice tone="danger" title="Nothing can be saved">
      The display can't write to its memory card, so it forgets changes made here when it restarts.
    </Notice>
  ) : null;

export default StorageNotice;
