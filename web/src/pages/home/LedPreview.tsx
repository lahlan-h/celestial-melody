import { useEffect, useRef, useState } from "react";

import { followPreview, PANEL_SIZE, type PreviewState } from "./previewStream";
import styles from "./LedPreview.module.css";

// How much of its cell an LED fills. The rest is the black of the panel.
const LED_SHARE = 0.78;
// An LED that is off is still there to be seen, faintly
const UNLIT = "#101113";

const STATE_WORDS: Record<PreviewState, string> = {
  connecting: "Connecting to the preview…",
  live: "",
  lost: "The preview stopped. Reconnecting…",
};

/** Draws a disc where each LED is, to cut the picture into. */
const drawMask = (cell: number): HTMLCanvasElement => {
  const mask = document.createElement("canvas");
  mask.width = mask.height = PANEL_SIZE * cell;
  const context = mask.getContext("2d")!;
  context.beginPath();
  for (let y = 0; y < PANEL_SIZE; y++) {
    for (let x = 0; x < PANEL_SIZE; x++) {
      const centreX = (x + 0.5) * cell;
      const centreY = (y + 0.5) * cell;
      const radius = (cell * LED_SHARE) / 2;
      context.moveTo(centreX + radius, centreY);
      context.arc(centreX, centreY, radius, 0, Math.PI * 2);
    }
  }
  context.fill();
  return mask;
};

/** The panel as it is right now: 64 by 64 round LEDs on black. */
const LedPreview = ({ description }: { description: string }) => {
  const panel = useRef<HTMLDivElement>(null);
  const canvas = useRef<HTMLCanvasElement>(null);
  const [state, setState] = useState<PreviewState>("connecting");

  useEffect(() => {
    const surround = panel.current!;
    const target = canvas.current!;
    const context = target.getContext("2d")!;
    // The frame at its own size, which one draw then enlarges
    const small = document.createElement("canvas");
    small.width = small.height = PANEL_SIZE;
    const smallContext = small.getContext("2d")!;
    let mask: HTMLCanvasElement | null = null;

    const draw = () => {
      if (mask === null) return;
      const size = target.width;
      context.globalCompositeOperation = "copy";
      context.imageSmoothingEnabled = false;
      context.drawImage(small, 0, 0, size, size);
      context.globalCompositeOperation = "lighten";
      context.fillStyle = UNLIT;
      context.fillRect(0, 0, size, size);
      context.globalCompositeOperation = "destination-in";
      context.drawImage(mask, 0, 0);
    };

    // Every LED gets the same whole number of the screen's pixels, or the grid shows bands
    const fit = () => {
      const pixelRatio = window.devicePixelRatio || 1;
      const cell = Math.floor((surround.clientWidth * pixelRatio) / PANEL_SIZE);
      if (cell < 1 || mask?.width === cell * PANEL_SIZE) return;
      mask = drawMask(cell);
      target.width = target.height = cell * PANEL_SIZE;
      target.style.width = target.style.height = `${(cell * PANEL_SIZE) / pixelRatio}px`;
      draw();
    };

    fit();
    const resizing = new ResizeObserver(fit);
    resizing.observe(surround);
    const stop = followPreview({
      onFrame: (pixels) => {
        smallContext.putImageData(new ImageData(pixels, PANEL_SIZE, PANEL_SIZE), 0, 0);
        draw();
      },
      onState: setState,
    });
    return () => {
      stop();
      resizing.disconnect();
    };
  }, []);

  return (
    <div ref={panel} className={styles.panel} data-state={state}>
      <canvas
        ref={canvas}
        className={styles.leds}
        role="img"
        aria-label={`Live preview of the display: ${description}`}
      />
      {state !== "live" && <p className={styles.words}>{STATE_WORDS[state]}</p>}
    </div>
  );
};

export default LedPreview;
