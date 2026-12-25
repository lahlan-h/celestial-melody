import type { Album, AlbumWithPhotos, Photo } from "../../api/types.ts";
import { image, json, Refusal, type MockRequest, type Route } from "../../../mock/http.ts";
import { paintLandscape, toPNG } from "../../../mock/picture.ts";
import type { Scenario } from "../../../mock/scenarios.ts";
import type { World } from "../../../mock/world.ts";

const MAX_ALBUMS = 50;
const MAX_PHOTOS = 500;
const MAX_UPLOAD_BYTES = 4 * 1024 * 1024;
const FOREVER = "private, max-age=31536000, immutable";

export interface MockPhoto extends Photo {
  /** Which landscape stands in for it. */
  seed: number;
  /** The picture itself, for one that was uploaded. */
  upload?: { type: string; bytes: Buffer };
}

interface MockAlbum {
  id: string;
  name: string;
  in_rotation: boolean;
  photos: MockPhoto[];
}

export interface PhotosWorld {
  albums: MockAlbum[];
}

let lastId = 0;
const makeId = () => (++lastId).toString(16).padStart(16, "0");

const makeAlbum = (name: string, isInRotation: boolean, photoCount: number, firstSeed = 0): MockAlbum => ({
  id: makeId(),
  name,
  in_rotation: isInRotation,
  photos: Array.from({ length: photoCount }, (_, index) => ({
    id: makeId(),
    added_at: new Date(Date.now() - (photoCount - index) * 3_600_000).toISOString(),
    seed: firstSeed + index,
  })),
});

export const createPhotos = (scenario: Scenario): PhotosWorld => {
  if (scenario.isFresh || scenario.isEmpty) return { albums: [] };
  return {
    albums: [
      makeAlbum("Summer at Wilsons Prom", true, 14),
      makeAlbum("Family", true, 32, 3),
      makeAlbum("Christmas 2025", false, 9, 6),
      makeAlbum("Every weekend since we moved", false, 210, 2),
      makeAlbum("New album", false, 0),
    ],
  };
};

const toAlbum = ({ id, name, in_rotation, photos }: MockAlbum): Album => ({
  id,
  name,
  in_rotation,
  photo_count: photos.length,
  cover_photo_id: photos[0]?.id ?? null,
});

const toAlbumWithPhotos = (album: MockAlbum): AlbumWithPhotos => ({
  ...toAlbum(album),
  photos: album.photos.map(({ id, added_at }) => ({ id, added_at })),
});

const findAlbum = ({ world, params }: MockRequest): MockAlbum => {
  const album = world.photos.albums.find(({ id }) => id === params.id);
  if (!album) throw new Refusal(404, "This album no longer exists.");
  return album;
};

const findPhoto = (world: World, id: string | undefined): MockPhoto => {
  const photo = world.photos.albums.flatMap((album) => album.photos).find((each) => each.id === id);
  if (!photo) throw new Refusal(404, "This photo no longer exists.");
  return photo;
};

/** A route that changes an album, which a card that cannot be written to refuses. */
const change = (method: string, path: string, answer: (request: MockRequest) => unknown, status?: number): Route =>
  json(method, path, (request) => {
    if (request.world.scenario.isReadOnly) throw new Refusal(500, "The display couldn't save this to its storage.");
    return answer(request);
  }, status);

const readName = (name: unknown): string => {
  const trimmed = typeof name === "string" ? name.trim() : "";
  if (trimmed === "" || trimmed.length > 40) throw new Refusal(400, "An album's name needs 1 to 40 characters.");
  return trimmed;
};

const addPhoto = (request: MockRequest): Photo => {
  const { world, bytes, contentType } = request;
  const album = findAlbum(request);
  if (!["image/jpeg", "image/png"].includes(contentType)) throw new Refusal(400, "Only JPEG and PNG photos can be added.");
  if (bytes.length > MAX_UPLOAD_BYTES) throw new Refusal(413, "This photo is too large: the most is 4 MB.");
  if (album.photos.length >= MAX_PHOTOS) throw new Refusal(409, "This album is full: it already has 500 photos.");
  if (world.settings.dev.storage_full) {
    throw new Refusal(507, "The display's storage is almost full. Remove some photos to make room.");
  }
  const photo = { id: makeId(), added_at: new Date().toISOString(), seed: 0, upload: { type: contentType, bytes } };
  album.photos.push(photo);
  return { id: photo.id, added_at: photo.added_at };
};

const reorder = (request: MockRequest): AlbumWithPhotos => {
  const album = findAlbum(request);
  const ids = request.body.photo_ids;
  const wanted = Array.isArray(ids) ? ids.map((id) => album.photos.find((photo) => photo.id === id)) : [];
  if (wanted.length !== album.photos.length || new Set(wanted).size !== wanted.length || wanted.includes(undefined)) {
    throw new Refusal(400, "The photos in this album have changed. Open it again, then reorder them.");
  }
  album.photos = wanted as MockPhoto[];
  return toAlbumWithPhotos(album);
};

const drawPhoto = (photo: MockPhoto, width: number, height: number) =>
  photo.upload ?? { type: "image/png", bytes: toPNG(paintLandscape(photo.seed), width, height) };

export const photosRoutes: Route[] = [
  json("GET", "/api/albums", ({ world }) => world.photos.albums.map(toAlbum)),
  change("POST", "/api/albums", ({ world, body }) => {
    const album = { ...makeAlbum("", true, 0), name: readName(body.name) };
    if (world.photos.albums.length >= MAX_ALBUMS) throw new Refusal(409, "There are already 50 albums, which is the most the display keeps.");
    world.photos.albums.push(album);
    return toAlbum(album);
  }, 201),
  json("GET", "/api/albums/:id", (request) => toAlbumWithPhotos(findAlbum(request))),
  change("PATCH", "/api/albums/:id", (request) => {
    const album = findAlbum(request);
    const { name, in_rotation } = request.body;
    if (name !== undefined) album.name = readName(name);
    if (typeof in_rotation === "boolean") album.in_rotation = in_rotation;
    return toAlbum(album);
  }),
  change("DELETE", "/api/albums/:id", (request) => {
    const album = findAlbum(request);
    request.world.photos.albums = request.world.photos.albums.filter((each) => each !== album);
    return "";
  }, 204),
  change("POST", "/api/albums/:id/photos", addPhoto, 201),
  change("DELETE", "/api/albums/:id/photos/:photoId", (request) => {
    const album = findAlbum(request);
    const photo = findPhoto(request.world, request.params.photoId);
    album.photos = album.photos.filter((each) => each !== photo);
    return "";
  }, 204),
  change("PUT", "/api/albums/:id/order", reorder),
  image("/api/photos/:id/image", ({ world, params }) => drawPhoto(findPhoto(world, params.id), 512, 384), FOREVER),
  image("/api/photos/:id/thumb", ({ world, params }) => drawPhoto(findPhoto(world, params.id), 192, 192), FOREVER),
];
