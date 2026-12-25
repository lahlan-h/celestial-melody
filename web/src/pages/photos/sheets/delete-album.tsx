import ConfirmSheet from "../../../components/ConfirmSheet";
import { notify } from "../../../messages";
import { navigate } from "../../../router/router";
import type { SheetProps } from "../../../sheets";
import { useAlbum } from "../albums";

const DeleteAlbum = ({ details }: SheetProps) => {
  const { album, deleteAlbum } = useAlbum(details.albumId!);
  const name = album.data?.name ?? "this album";

  return (
    <ConfirmSheet
      title={`Delete ${name}?`}
      text={describeDeletion(album.data?.photos.length)}
      confirmText="Delete"
      busyText="Deleting…"
      onConfirm={deleteAlbum}
      onDone={() => {
        navigate("photos");
        notify(`${album.data?.name ?? "Album"} deleted`);
      }}
    />
  );
};

const describeDeletion = (photoCount: number | undefined): string => {
  if (photoCount === 0) return "It has no photos in it.";
  const its =
    photoCount === undefined ? "Its photos go" : photoCount === 1 ? "Its photo goes" : `Its ${photoCount} photos go`;
  return `${its} too. The ones on your phone are not touched.`;
};

export default DeleteAlbum;
