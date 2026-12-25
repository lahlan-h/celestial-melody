import ConfirmSheet from "../../../components/ConfirmSheet";
import { notify } from "../../../messages";
import { closeSheets } from "../../../router/sheets";
import type { SheetProps } from "../../../sheets";
import { useAlbum } from "../albums";

const RemovePhoto = ({ details }: SheetProps) => {
  const { removePhoto } = useAlbum(details.albumId!);

  return (
    <ConfirmSheet
      title="Remove this photo?"
      text="It is deleted from the display. The one on your phone is not touched."
      confirmText="Remove"
      busyText="Removing…"
      onConfirm={() => removePhoto(details.photoId!)}
      onDone={() => {
        closeSheets();
        notify("Photo removed");
      }}
    />
  );
};

export default RemovePhoto;
