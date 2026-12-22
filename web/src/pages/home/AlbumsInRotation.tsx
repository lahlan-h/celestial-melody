import { send, toApiError } from "../../api/client";
import { useStatus } from "../../api/status";
import type { Album } from "../../api/types";
import { useResource } from "../../api/useResource";
import Button from "../../components/Button";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import Skeleton from "../../components/Skeleton";
import { notifyError } from "../../components/Toasts";
import Toggle from "../../components/Toggle";
import { formatCount } from "../../display/format";
import { navigate, toHref } from "../../router/router";

// More than this and Home would be a list of albums; the rest are one tap away
const SHOWN_ALBUMS = 6;

/** Which albums the slideshow takes its photos from. */
const AlbumsInRotation = () => {
  const albums = useResource<Album[]>("/api/albums");
  const { refresh: refreshStatus } = useStatus();

  const setInRotation = async (album: Album, isInRotation: boolean) => {
    const show = (change: Partial<Album>) =>
      albums.change((all) => all.map((each) => (each.id === album.id ? { ...each, ...change } : each)));
    show({ in_rotation: isInRotation });
    try {
      await send("PATCH", `/api/albums/${album.id}`, { in_rotation: isInRotation });
      void refreshStatus();
    } catch (error) {
      // Only this album goes back: another may have been switched meanwhile
      show({ in_rotation: !isInRotation });
      notifyError(toApiError(error));
    }
  };

  return (
    <ResourceView
      resource={albums}
      errorTitle="Couldn't load your albums"
      skeleton={
        <Group title="Albums in rotation">
          <Skeleton rows={3} />
        </Group>
      }
    >
      {(all) => (
        <Group title="Albums in rotation">
          {all.length === 0 && (
            <EmptyState title="No albums yet" text="Make one and add photos to see them on the display.">
              <Button tone="plain" text="Go to Photos" action={() => navigate("photos")} />
            </EmptyState>
          )}
          {all.slice(0, SHOWN_ALBUMS).map((album) => (
            <Row key={album.id} label={album.name} detail={formatCount(album.photo_count, "photo")}>
              <Toggle
                label={`${album.name} in rotation`}
                isOn={album.in_rotation}
                setIsOn={(isOn) => void setInRotation(album, isOn)}
              />
            </Row>
          ))}
          {all.length > SHOWN_ALBUMS && <Row label={`All ${all.length} albums`} href={toHref("photos")} />}
        </Group>
      )}
    </ResourceView>
  );
};

export default AlbumsInRotation;
