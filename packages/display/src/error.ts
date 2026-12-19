import { Frame, WIDTH, HEIGHT } from "./types";

const DOT_SIZE = 3;
const ERROR_RED = 0xff0000;

/**
 * Takes a frame and returns the frame with an error dot in the corner
 */
export function drawErrorDot(frame: Frame): Frame {
  const dottedFrame = [...frame];

  const dotHorizontalPointer = WIDTH - DOT_SIZE;

  for (let y = 0; y < DOT_SIZE; y++) {
    for (let x = dotHorizontalPointer; x < DOT_SIZE + dotHorizontalPointer; x++) {
      dottedFrame[y * WIDTH + x] = ERROR_RED;
    }
  }

  return dottedFrame;
}
