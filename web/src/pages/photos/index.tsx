import type { PageProps } from "../../Shell";
import AlbumPage from "./AlbumPage";
import AlbumsPage from "./AlbumsPage";

const Photos = ({ detail }: PageProps) => (detail === null ? <AlbumsPage /> : <AlbumPage albumId={detail} />);

export default Photos;
