export const PANEL_SIZE = 64;
const FRAME_BYTES = PANEL_SIZE * PANEL_SIZE * 3;
const RETRY_MS = 3_000;

export type PreviewState = "connecting" | "live" | "lost";

/**
 * Turns one frame of the preview, the base64 of 64 rows of 64 R G B pixels, into the RGBA a canvas takes.
 * Returns null for anything else.
 */
export const decodeFrame = (text: string): Uint8ClampedArray<ArrayBuffer> | null => {
  let bytes: string;
  try {
    bytes = atob(text);
  } catch {
    return null;
  }
  if (bytes.length !== FRAME_BYTES) return null;

  const pixels = new Uint8ClampedArray(PANEL_SIZE * PANEL_SIZE * 4);
  for (let from = 0, to = 0; from < FRAME_BYTES; from += 3, to += 4) {
    pixels[to] = bytes.charCodeAt(from);
    pixels[to + 1] = bytes.charCodeAt(from + 1);
    pixels[to + 2] = bytes.charCodeAt(from + 2);
    pixels[to + 3] = 255;
  }
  return pixels;
};

interface PreviewListener {
  onFrame: (pixels: Uint8ClampedArray<ArrayBuffer>) => void;
  onState: (state: PreviewState) => void;
}

/** Follows what the panel shows until the returned function is called. A stream that ends is opened again. */
export const followPreview = ({ onFrame, onState }: PreviewListener): (() => void) => {
  let stream: EventSource | null = null;
  let retry: ReturnType<typeof setTimeout> | undefined;

  const close = () => {
    clearTimeout(retry);
    stream?.close();
    stream = null;
  };

  const open = () => {
    close();
    // Frames nobody looks at would only take the display's Wi-Fi
    if (document.hidden) return;

    stream = new EventSource("/api/preview");
    stream.addEventListener("frame", (event: MessageEvent<string>) => {
      const pixels = decodeFrame(event.data);
      if (pixels === null) return;
      onFrame(pixels);
      onState("live");
    });
    stream.onerror = () => {
      onState("lost");
      // A browser reopens a stream that was cut, but gives up on one that was refused
      close();
      retry = setTimeout(open, RETRY_MS);
    };
  };

  open();
  document.addEventListener("visibilitychange", open);
  return () => {
    document.removeEventListener("visibilitychange", open);
    close();
  };
};
