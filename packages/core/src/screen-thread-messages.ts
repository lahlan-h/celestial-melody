import type { Frame, StatusName } from "@celestial-melody/display";

// Sent by the drawing thread once it has the panel and can draw
export const READY = "ready";

/**
 * A scene named rather than handed over, as the drawing thread makes it and a function can't be sent there
 */
export type SceneDescription =
  | { name: "startup" }
  | { name: "stillStarting" }
  | { name: "qr"; url: string }
  | { name: "record" };

/**
 * What the record scene shows. With no album art it rests on the logo
 */
export interface Record {
  albumArt: Frame | undefined;
  isSpinning: boolean;
}

export type ScreenRequest =
  | { request: "show"; scene: SceneDescription }
  | { request: "updateRecord"; record: Record }
  | { request: "showStatus"; statusName: StatusName }
  | { request: "hideStatus"; statusName: StatusName }
  | { request: "showStatusFor"; statusName: StatusName; durationMs: number }
  | { request: "turnOff"; turnedOffSignal: SharedArrayBuffer };
