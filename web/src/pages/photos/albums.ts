import { send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { Album, AlbumWithPhotos } from "../../api/types";
import { setResource, useResource } from "../../api/useResource";
import { notifyError } from "../../messages";
import { moveItem } from "./order";
import { uploads } from "./upload/uploads";

/** The display's limits. */
export const MAX_ALBUMS = 50;
export const MAX_PHOTOS = 500;

export const toAlbumPath = (id: string) => `/api/albums/${encodeURIComponent(id)}`;

/** Every album, and what can be done with them from outside. */
export const useAlbums = () => {
  const albums = useResource<Album[]>("/api/albums");
  const { refresh: refreshStatus } = useStatus();

  /** Shows a change to one album, leaving alone what is done to the others meanwhile. */
  const showChange = (id: string, change: Partial<Album>) =>
    albums.change((all) => all.map((each) => (each.id === id ? { ...each, ...change } : each)));

  /** Resolves to whether the display took it. */
  const setInRotation = async ({ id }: Album, isInRotation: boolean): Promise<boolean> => {
    showChange(id, { in_rotation: isInRotation });
    try {
      await send("PATCH", toAlbumPath(id), { in_rotation: isInRotation });
      void refreshStatus();
      return true;
    } catch (error) {
      showChange(id, { in_rotation: !isInRotation });
      notifyError(toApiError(error));
      void albums.refresh();
      return false;
    }
  };

  const createAlbum = async (name: string): Promise<Album> => {
    const album = await send<Album>("POST", "/api/albums", { name });
    albums.change((all) => [...all, album]);
    setResource<AlbumWithPhotos>(toAlbumPath(album.id), { ...album, photos: [] });
    return album;
  };

  return { albums, showChange, setInRotation, createAlbum };
};

// One after the other: two quick moves could otherwise arrive the wrong way round
let lastOrderSave = Promise.resolve();

/** One album with its photos, and what can be done with them. What can be refused is thrown, except a move. */
export const useAlbum = (id: string) => {
  const album = useResource<AlbumWithPhotos>(toAlbumPath(id));
  const { albums, showChange } = useAlbums();
  const { refresh: refreshStatus } = useStatus();

  /** Shows the photo in its new place at once, and back in the old one with a message if that is refused. */
  const movePhoto = (from: number, to: number) => {
    if (!album.data) return;
    const photos = moveItem(album.data.photos, from, to);
    const undo = album.change((shown) => ({ ...shown, photos }));
    lastOrderSave = lastOrderSave.then(async () => {
      try {
        await send("PUT", `${toAlbumPath(id)}/order`, { photo_ids: photos.map((photo) => photo.id) });
        void albums.refresh();
      } catch (error) {
        undo();
        void album.refresh();
        notifyError(toApiError(error));
      }
    });
  };

  /** Sends a change of the album. It may be refused because the album has been deleted, and the page then says so. */
  const sendChange = async (...request: Parameters<typeof send>) => {
    try {
      await send(...request);
    } catch (error) {
      void album.refresh();
      throw error;
    }
  };

  const removePhoto = async (photoId: string) => {
    await sendChange("DELETE", `${toAlbumPath(id)}/photos/${photoId}`);
    album.change((shown) => ({ ...shown, photos: shown.photos.filter((photo) => photo.id !== photoId) }));
    void albums.refresh();
    void refreshStatus();
  };

  const rename = async (name: string) => {
    await sendChange("PATCH", toAlbumPath(id), { name });
    showChange(id, { name });
    album.change((shown) => ({ ...shown, name }));
  };

  const deleteAlbum = async () => {
    await sendChange("DELETE", toAlbumPath(id));
    uploads.cancel(id);
    albums.change((all) => all.filter((each) => each.id !== id));
    void refreshStatus();
  };

  return { album, movePhoto, removePhoto, rename, deleteAlbum };
};
