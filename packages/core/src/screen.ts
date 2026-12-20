import { createFrame, drawStatusIndicator, isSameFrame } from "@celestial-melody/display";
import type { Display, Frame, Scene, StatusName } from "@celestial-melody/display";

const FRAMES_PER_SECOND = 30;

/**
 * What the panel is showing: one scene at a time, with a status indicator in its corner when there is one.
 * Everything that draws goes through here, so nothing else keeps a timer of its own
 */
export class Screen {
  private readonly display: Display;
  private scene: Scene | undefined;
  // Times here are read from performance.now(), which only ever counts up. The Pi has no battery clock, so
  // its date jumps forward when it gets the time from the internet, and an animation timed by it would skip
  private sceneShownAt = 0;
  // In the order they were shown, so the last is the newest
  private readonly statusesShownAt = new Map<StatusName, number>();
  private frameOnDisplay: Frame | undefined;

  constructor(display: Display) {
    this.display = display;
    setInterval(() => this.drawNextFrame(), 1000 / FRAMES_PER_SECOND);
  }

  /**
   * Puts a scene on the panel in place of the one it was showing
   */
  show(scene: Scene): void {
    this.scene = scene;
    this.sceneShownAt = performance.now();
  }

  /**
   * Shows a status in the panel's corner until it is hidden. When there are several, the newest is drawn
   */
  showStatus(statusName: StatusName): void {
    this.statusesShownAt.delete(statusName);
    this.statusesShownAt.set(statusName, performance.now());
  }

  hideStatus(statusName: StatusName): void {
    this.statusesShownAt.delete(statusName);
  }

  /**
   * Shows a status that hides itself, for something that has happened rather than something going on
   */
  showStatusFor(statusName: StatusName, durationMs: number): void {
    this.showStatus(statusName);
    setTimeout(() => this.hideStatus(statusName), durationMs);
  }

  /**
   * Leaves the panel dark
   */
  turnOff(): void {
    const darkFrame = createFrame();

    // A frame goes onto the panel at the refresh after it is sent, and sending another waits for that
    // refresh. Sent once, the app could be gone before the panel had gone dark
    this.display.show(darkFrame);
    this.display.show(darkFrame);
  }

  private drawNextFrame(): void {
    if (!this.scene) return;

    const now = performance.now();
    let frame = this.scene.drawFrame(now - this.sceneShownAt);

    const newestStatus = [...this.statusesShownAt].at(-1);
    if (newestStatus) {
      const [statusName, shownAt] = newestStatus;
      frame = drawStatusIndicator(frame, statusName, now - shownAt);
    }

    // Sending a frame holds the app up until the panel's next refresh, so a picture that hasn't changed
    // (a paused record, a QR code) isn't sent again
    if (this.frameOnDisplay && isSameFrame(frame, this.frameOnDisplay)) return;

    this.display.show(frame);
    this.frameOnDisplay = frame;
  }
}
