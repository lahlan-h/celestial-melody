import type { PageProps } from "../../Shell";
import AlbumPage from "./AlbumPage";
import AlbumsPage from "./AlbumsPage";

const Photos = ({ detail, mode }: PageProps) =>
  detail === null ? <AlbumsPage /> : <AlbumPage albumId={detail} isRearranging={mode === "rearrange"} />;

export default Photos;
