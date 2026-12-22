import { send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { Album, AlbumWithPhotos } from "../../api/types";
import { useResource } from "../../api/useResource";
import { notifyError } from "../../components/Toasts";

/** The display's limit for one album. */
export const MAX_PHOTOS = 500;

/** Every album, and the way to take one in or out of the slideshow. */
export const useAlbums = () => {
  const albums = useResource<Album[]>("/api/albums");
  const { refresh: refreshStatus } = useStatus();

  /** Shows a change to one album, leaving alone what is done to the others meanwhile. */
  const showChange = (id: string, change: Partial<Album>) =>
    albums.change((all) => all.map((each) => (each.id === id ? { ...each, ...change } : each)));

  const setInRotation = async ({ id }: Album, isInRotation: boolean) => {
    showChange(id, { in_rotation: isInRotation });
    try {
      await send("PATCH", `/api/albums/${id}`, { in_rotation: isInRotation });
      void refreshStatus();
    } catch (error) {
      showChange(id, { in_rotation: !isInRotation });
      notifyError(toApiError(error));
    }
  };

  return { albums, showChange, setInRotation };
};

export const useAlbum = (id: string) => useResource<AlbumWithPhotos>(`/api/albums/${encodeURIComponent(id)}`);
