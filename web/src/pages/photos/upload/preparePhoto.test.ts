import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { fitWithin, preparePhoto } from "./preparePhoto";

test.each([
  ["a landscape photo", { width: 4032, height: 3024 }, { width: 512, height: 384 }],
  ["a portrait photo", { width: 3024, height: 4032 }, { width: 384, height: 512 }],
  ["a square photo", { width: 1000, height: 1000 }, { width: 512, height: 512 }],
  ["a photo that fits already", { width: 300, height: 200 }, { width: 300, height: 200 }],
  ["a photo exactly at the limit", { width: 512, height: 100 }, { width: 512, height: 100 }],
  ["a panorama too thin to scale", { width: 20_000, height: 10 }, { width: 512, height: 1 }],
])("%s fits within the limit in its own shape", (_, size, expected) => {
  expect(fitWithin(size, 512)).toEqual(expected);
});

const photo = (type = "image/jpeg", size = 3) => {
  const file = new File(["abc"], "a.jpg", { type });
  Object.defineProperty(file, "size", { value: size });
  return file;
};

// jsdom draws nothing: what is checked is what the browser is asked to do
const drawImage = vi.fn();
let jpeg: Blob | null;
beforeEach(() => {
  jpeg = new Blob(["small"], { type: "image/jpeg" });
  vi.spyOn(HTMLCanvasElement.prototype, "getContext").mockReturnValue({ drawImage } as never);
  vi.spyOn(HTMLCanvasElement.prototype, "toBlob").mockImplementation((done) => done(jpeg));
  URL.createObjectURL = () => "blob:photo";
  URL.revokeObjectURL = vi.fn();
});
afterEach(() => {
  vi.restoreAllMocks();
  drawImage.mockClear();
});

test("a photo is drawn the right way up at its new size, and its memory given back", async () => {
  const bitmap = { width: 4032, height: 3024, close: vi.fn() };
  const createImageBitmap = vi.fn(async () => bitmap);
  vi.stubGlobal("createImageBitmap", createImageBitmap);
  const file = photo();

  expect(await preparePhoto(file)).toBe(jpeg);
  expect(createImageBitmap).toHaveBeenCalledWith(file, { imageOrientation: "from-image" });
  expect(drawImage).toHaveBeenCalledWith(bitmap, 0, 0, 512, 384);
  expect(HTMLCanvasElement.prototype.toBlob).toHaveBeenCalledWith(expect.anything(), "image/jpeg", 0.9);
  expect(bitmap.close).toHaveBeenCalled();
});

test("a photo that only an image element can open is opened by one", async () => {
  vi.stubGlobal("createImageBitmap", async () => Promise.reject(new TypeError("unknown option")));
  HTMLImageElement.prototype.decode = async () => {};
  await preparePhoto(photo());
  expect(drawImage.mock.calls[0]![0]).toBeInstanceOf(HTMLImageElement);
  expect(URL.revokeObjectURL).toHaveBeenCalledWith("blob:photo");
});

test("a kind the phone cannot open, a file that is no photo and one far too large each say so", async () => {
  vi.stubGlobal("createImageBitmap", async () => Promise.reject(new Error()));
  HTMLImageElement.prototype.decode = async () => Promise.reject(new Error());
  await expect(preparePhoto(photo("image/heic"))).rejects.toThrow("Your phone can't open this photo.");
  await expect(preparePhoto(photo("video/mp4"))).rejects.toThrow("This isn't a photo.");
  await expect(preparePhoto(photo("image/jpeg", 200 * 1024 * 1024))).rejects.toThrow("too large");
});

test("a canvas the phone has no memory for is a failure, not an empty photo", async () => {
  vi.stubGlobal("createImageBitmap", async () => ({ width: 10, height: 10, close: () => {} }));
  jpeg = null;
  await expect(preparePhoto(photo())).rejects.toThrow("ran out of memory");
});
