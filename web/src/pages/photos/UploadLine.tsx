import Note from "../../components/Note";
import Word from "../../components/Word";
import { openSheet } from "../../router/sheets";
import { describeUploads } from "./sentences";
import type { Upload } from "./upload/queue";

interface UploadLineProps {
  album: { id: string; name: string };
  /** Every photo on its way, to whichever album. */
  uploads: readonly Upload[];
}

/** How an album's new photos are getting on, which opens the rest of it. Nothing when there are none. */
const UploadLine = ({ album, uploads }: UploadLineProps) => {
  const own = uploads.filter((upload) => upload.albumId === album.id);
  if (own.length === 0) return null;

  return (
    <Note>
      <Word action={() => openSheet("adding", { albumId: album.id })}>{describeUploads(own, album.name)}</Word>
    </Note>
  );
};

export default UploadLine;
