// Makes a photo small enough for the display before it leaves the phone: a camera's 5 MB becomes about 60 kB,
// and where the photo was taken stays behind.

const LONGEST_SIDE = 512;
const JPEG_QUALITY = 0.9;
// Opened, a photo takes far more memory than its file does, and a phone closes a page that asks for too much
const LARGEST_FILE_BYTES = 80 * 1024 * 1024;

/** A photo the phone itself could not get ready. Its message is a sentence for the owner. */
export class PhotoError extends Error {}

export interface Size {
  width: number;
  height: number;
}

/** The largest size of the same shape whose long side fits the limit. A photo that fits already keeps its own. */
export const fitWithin = ({ width, height }: Size, longestSide: number): Size => {
  const scale = Math.min(1, longestSide / Math.max(width, height));
  // A panorama's short side must not round away to nothing
  return { width: Math.max(1, Math.round(width * scale)), height: Math.max(1, Math.round(height * scale)) };
};

/** Turns a photo chosen on the phone into the JPEG that is sent, the right way up. */
export const preparePhoto = async (file: File): Promise<Blob> => {
  if (file.type !== "" && !file.type.startsWith("image/")) throw new PhotoError("This isn't a photo.");
  if (file.size > LARGEST_FILE_BYTES) {
    throw new PhotoError("This photo is too large for your phone to make smaller.");
  }
  const { picture, size, release } = await openPicture(file);
  try {
    return await drawAsJPEG(picture, fitWithin(size, LONGEST_SIDE));
  } finally {
    release();
  }
};

interface OpenPicture {
  picture: CanvasImageSource;
  size: Size;
  release: () => void;
}

const openPicture = async (file: File): Promise<OpenPicture> => {
  try {
    const bitmap = await createImageBitmap(file, { imageOrientation: "from-image" });
    return { picture: bitmap, size: bitmap, release: () => bitmap.close() };
  } catch {
    // Some phones open a kind of photo, or know this way of turning it, only as an image element
    return openAsImage(file);
  }
};

const openAsImage = async (file: File): Promise<OpenPicture> => {
  const url = URL.createObjectURL(file);
  const release = () => URL.revokeObjectURL(url);
  const image = new Image();
  image.src = url;
  try {
    await image.decode();
  } catch {
    release();
    throw new PhotoError("Your phone can't open this photo. Save it as a JPEG, then add it again.");
  }
  return { picture: image, size: { width: image.naturalWidth, height: image.naturalHeight }, release };
};

const drawAsJPEG = async (picture: CanvasImageSource, { width, height }: Size): Promise<Blob> => {
  const canvas = document.createElement("canvas");
  canvas.width = width;
  canvas.height = height;
  const context = canvas.getContext("2d");
  if (context) {
    context.imageSmoothingQuality = "high";
    context.drawImage(picture, 0, 0, width, height);
  }
  const jpeg = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, "image/jpeg", JPEG_QUALITY));
  if (!context || !jpeg) throw new PhotoError("Your phone ran out of memory for this photo. Try it by itself.");
  return jpeg;
};
