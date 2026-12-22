import { useState } from "react";

import { send } from "../../api/client";
import { useStatus } from "../../api/status";
import type { Album, AlbumWithPhotos, Status } from "../../api/types";
import { setResource } from "../../api/useResource";
import Button from "../../components/Button";
import EmptyState from "../../components/EmptyState";
import Group from "../../components/Group";
import Heading from "../../components/Heading";
import Page from "../../components/Page";
import ResourceView from "../../components/ResourceView";
import Row from "../../components/Row";
import Skeleton from "../../components/Skeleton";
import { formatBytes, formatCount } from "../../display/format";
import { navigate } from "../../router/router";
import AlbumCard from "./AlbumCard";
import { useAlbums } from "./albums";
import NameDialog from "./NameDialog";
import { findStorageTrouble } from "./storage";
import StorageNotice from "./StorageNotice";
import UploadPanel from "./UploadPanel";
import { useUploadEvents, useUploads } from "./upload/uploads";
import styles from "./AlbumsPage.module.css";

const SKELETON_CARDS = 4;

/** Every album as a cover, with its place in the slideshow. */
const AlbumsPage = () => {
  const { albums, setInRotation } = useAlbums();
  const status = useStatus();
  const uploads = useUploads();
  const [isNaming, setIsNaming] = useState(false);
  const trouble = findStorageTrouble(status.data?.storage);

  useUploadEvents({
    onFinished: () => {
      void albums.refresh();
      void status.refresh();
    },
  });

  const createAlbum = async (name: string) => {
    const album = await send<Album>("POST", "/api/albums", { name });
    albums.change((all) => [...all, album]);
    setResource<AlbumWithPhotos>(`/api/albums/${album.id}`, { ...album, photos: [] });
    navigate("photos", album.id);
  };

  const newAlbumButton = (
    <Button text="New album" action={() => setIsNaming(true)} disabled={trouble === "read-only"} />
  );

  return (
    <Page isWide>
      <Heading title="Photos" blurb={albums.data?.length === 0 ? undefined : "The slideshow goes through the albums that are switched on."} />
      <StorageNotice trouble={trouble} />
      <ResourceView
        resource={albums}
        errorTitle="Couldn't load your albums"
        skeleton={
          <div className={styles.grid}>
            {Array.from({ length: SKELETON_CARDS }, (_, card) => (
              <Skeleton key={card} shape="5 / 7" />
            ))}
          </div>
        }
      >
        {(all) =>
          all.length === 0 ? (
            <EmptyState
              title="No albums yet"
              text="Make one for a holiday, a person or a season, then add photos from your phone."
            >
              {newAlbumButton}
            </EmptyState>
          ) : (
            <>
              <div className={styles.action}>{newAlbumButton}</div>
              {all.map((album) => (
                <UploadPanel
                  key={album.id}
                  albumId={album.id}
                  albumName={album.name}
                  uploads={uploads}
                />
              ))}
              <ul className={styles.grid}>
                {all.map((album) => (
                  <li key={album.id}>
                    <AlbumCard album={album} setInRotation={(isOn) => void setInRotation(album, isOn)} />
                  </li>
                ))}
              </ul>
            </>
          )
        }
      </ResourceView>
      {status.data && <StorageUse storage={status.data.storage} />}

      {isNaming && (
        <NameDialog
          title="New album"
          submitText="Create"
          busyText="Creating…"
          onSubmit={createAlbum}
          onClose={() => setIsNaming(false)}
        />
      )}
    </Page>
  );
};

const MEGABYTE = 1024 ** 2;

const StorageUse = ({ storage }: { storage: Status["storage"] }) => {
  const { photo_count, photos_bytes, free_bytes, total_bytes } = storage;
  const used = photos_bytes < MEGABYTE ? "less than 1 MB" : formatBytes(photos_bytes);

  return (
    <Group title="Memory card">
      <Row
        label="Photos"
        value={photo_count === 0 ? "None" : `${formatCount(photo_count, "photo")}, ${used}`}
      />
      <Row
        label="Free"
        value={total_bytes === 0 ? "Not available" : `${formatBytes(free_bytes)} of ${formatBytes(total_bytes)}`}
      />
    </Group>
  );
};

export default AlbumsPage;
