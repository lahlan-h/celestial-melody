import Sheet, { useLeaveSheet } from "../../../components/Sheet";
import { formatCount } from "../../../display/format";
import { navigate } from "../../../router/router";
import type { SheetProps } from "../../../sheets";
import { useAlbums } from "../albums";
import NameForm from "../NameForm";
import { addTo, useNewPhotos } from "../newPhotos";

/** Makes an album: an empty one that is opened, or one for the photos that wait on the sheet below. */
const NewAlbum = ({ details }: SheetProps) => {
  const { createAlbum } = useAlbums();
  const { waiting } = useNewPhotos();
  const leave = useLeaveSheet();
  const isForPhotos = details.purpose === "adding" && waiting.length > 0;

  const create = async (name: string) => {
    const album = await createAlbum(name);
    if (!isForPhotos) return navigate("photos", album.id);
    await addTo(album.id, waiting);
    leave();
  };

  return (
    <Sheet title="New album" exit="cancel">
      <NameForm
        submitText={isForPhotos ? `Add ${formatCount(waiting.length, "photo")}` : "Make album"}
        busyText="Making it…"
        onSubmit={create}
      />
    </Sheet>
  );
};

export default NewAlbum;
