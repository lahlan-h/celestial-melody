// What the skies are drawn with: the one behind the pages, and the Weather page's.

/** Sizes a canvas for the screen's own pixels, and returns a pen that counts in the page's. */
export const fitCanvas = (canvas: HTMLCanvasElement, width: number, height: number): CanvasRenderingContext2D => {
  const scale = Math.min(window.devicePixelRatio || 1, 2);
  canvas.width = Math.round(width * scale);
  canvas.height = Math.round(height * scale);
  const pen = canvas.getContext("2d")!;
  pen.setTransform(scale, 0, 0, scale, 0, 0);
  return pen;
};

/** Fills a four-pointed star with curved sides, as in the owner's logo. */
export const fillStar = (pen: CanvasRenderingContext2D, x: number, y: number, reach: number) => {
  pen.beginPath();
  pen.moveTo(x, y - reach);
  pen.quadraticCurveTo(x, y, x + reach, y);
  pen.quadraticCurveTo(x, y, x, y + reach);
  pen.quadraticCurveTo(x, y, x - reach, y);
  pen.quadraticCurveTo(x, y, x, y - reach);
  pen.fill();
};

export const fillDot = (pen: CanvasRenderingContext2D, x: number, y: number, radius: number) => {
  pen.beginPath();
  pen.arc(x, y, radius, 0, Math.PI * 2);
  pen.fill();
};

/** Numbers from 0 to 1 that look random and are the same every time, so that a sky keeps its stars. */
export const makeRandom = (seed: number) => {
  let state = seed;
  return () => (state = (state * 16_807) % 2_147_483_647) / 2_147_483_647;
};
