import { useEffect, useRef, useState } from "react";

import { followPreview, PANEL_SIZE, type PreviewState } from "../display/previewStream";
import { beginFlyBy } from "../motion/flyBy";
import { DARK, LAMP_COUNT, type LampEffect } from "../motion/lamps";
import { prefersReducedMotion } from "../motion/reducedMotion";
import { makeTip, type Tip } from "../motion/tip";
import lampStyles from "./Lamps.module.css";
import styles from "./LivePicture.module.css";

const MOST_WIDTH = 380;
/** The light round the panel is blurred, so it need not follow every frame. */
const GLOW_MS = 600;

const STATE_WORDS: Record<PreviewState, string> = {
  connecting: "Waiting for the picture…",
  live: "",
  lost: "The picture stopped. Trying again…",
};

interface LivePictureProps {
  /** What the panel shows, for a screen reader. */
  description: string;
  /** From 1 to 100. A dim panel is a dim picture. */
  brightness: number;
  /** Turned off, the picture tips over. Undefined while nobody knows yet. */
  isOn: boolean | undefined;
}

interface Painter {
  setEffect: (effect: LampEffect | null) => void;
  /** What the panel shows, whatever is drawn over it. */
  live: Uint32Array;
}

/** Paints frames and effects onto the two canvases, at most once for each of the screen's own frames. */
const createPainter = (leds: HTMLCanvasElement, glow: HTMLCanvasElement) => {
  const pen = leds.getContext("2d")!;
  const glowPen = glow.getContext("2d")!;
  const image = new ImageData(PANEL_SIZE, PANEL_SIZE);
  const lamps = new Uint32Array(image.data.buffer);
  const live = new Uint32Array(LAMP_COUNT).fill(DARK);
  let effect: LampEffect | null = null;
  let frame = 0;
  let glowedAt = -Infinity;
  let glowing: ReturnType<typeof setTimeout> | undefined;

  const paintGlow = () => {
    glowedAt = performance.now();
    glowPen.putImageData(image, 0, 0);
  };

  const paint = (now: number) => {
    frame = 0;
    const state = effect?.draw(live, lamps, now) ?? "over";
    if (state === "over") {
      effect = null;
      lamps.set(live);
    }
    pen.putImageData(image, 0, 0);
    effect?.decorate?.(pen);
    if (state === "moving") request();

    clearTimeout(glowing);
    const rest = state === "over" ? glowedAt + GLOW_MS - now : 0;
    if (rest <= 0) paintGlow();
    else glowing = setTimeout(paintGlow, rest);
  };
  const request = () => {
    if (frame === 0) frame = requestAnimationFrame(paint);
  };

  return {
    live,
    showFrame: (pixels: Uint8ClampedArray<ArrayBuffer>) => {
      live.set(new Uint32Array(pixels.buffer));
      request();
    },
    setEffect: (next: LampEffect | null) => {
      effect = next;
      request();
    },
    stop: () => {
      cancelAnimationFrame(frame);
      clearTimeout(glowing);
    },
  };
};

/** The panel as it is right now, as large as its place allows, with its light on the page round it. */
const LivePicture = ({ description, brightness, isOn }: LivePictureProps) => {
  const stage = useRef<HTMLDivElement>(null);
  const panel = useRef<HTMLDivElement>(null);
  const leds = useRef<HTMLCanvasElement>(null);
  const glow = useRef<HTMLCanvasElement>(null);
  const painter = useRef<Painter | null>(null);
  const [state, setState] = useState<PreviewState>("connecting");

  useEffect(() => {
    const [place, frame, light] = [stage.current!, panel.current!, glow.current!];
    // Every LED gets the same whole number of the screen's pixels, or some rows look thicker than others
    const fit = () => {
      const { clientWidth, clientHeight } = place;
      const pixelRatio = window.devicePixelRatio || 1;
      const room = Math.min(clientWidth, clientHeight, MOST_WIDTH);
      const size = `${(Math.floor((room * pixelRatio) / PANEL_SIZE) * PANEL_SIZE) / pixelRatio}px`;
      for (const element of [frame, light]) {
        element.style.width = size;
        element.style.height = size;
      }
    };
    fit();
    const resizing = new ResizeObserver(fit);
    resizing.observe(place);

    const paints = createPainter(leds.current!, light);
    painter.current = paints;
    const stopFollowing = followPreview({ onFrame: paints.showFrame, onState: setState });

    // Two frames on, the page has its final place and the browser is idle
    let waiting = requestAnimationFrame(() => {
      waiting = requestAnimationFrame(() => {
        const flight = beginFlyBy(frame);
        if (flight) paints.setEffect(flight);
      });
    });
    return () => {
      cancelAnimationFrame(waiting);
      stopFollowing();
      paints.stop();
      painter.current = null;
      resizing.disconnect();
    };
  }, []);

  const wasOn = useRef(isOn);
  const tip = useRef<Tip | null>(null);
  useEffect(() => {
    const before = wasOn.current;
    wasOn.current = isOn;
    const paints = painter.current;
    if (!paints || before === undefined || isOn === undefined || before === isOn) return;

    if (prefersReducedMotion()) {
      tip.current = isOn ? null : makeTip(paints.live.slice());
      tip.current?.lieStill();
      paints.setEffect(tip.current);
      leds.current!.animate([{ opacity: 0.2 }, { opacity: 0.35 + 0.65 * (brightness / 100) }], 180);
      return;
    }
    if (isOn) {
      // A picture that was not seen to fall has nothing to rise from: the panel lights up by itself
      tip.current?.turn(true);
    } else if (tip.current?.isRising()) {
      tip.current.turn(false);
    } else {
      tip.current = makeTip(paints.live.slice());
    }
    if (tip.current) paints.setEffect(tip.current);
  }, [isOn, brightness]);

  const light = brightness / 100;
  return (
    <div ref={stage} className={styles.stage} data-state={state}>
      <canvas
        ref={glow}
        className={styles.glow}
        style={{ opacity: `calc(var(--glow) * ${(0.15 + light).toFixed(2)})` }}
        width={PANEL_SIZE}
        height={PANEL_SIZE}
        aria-hidden="true"
      />
      <div ref={panel} className={styles.panel} role="img" aria-label={`The display, live: ${description}`}>
        <canvas
          ref={leds}
          className={lampStyles.picture}
          style={{ opacity: 0.35 + 0.65 * light }}
          width={PANEL_SIZE}
          height={PANEL_SIZE}
        />
      </div>
      {state !== "live" && <p className={styles.words}>{STATE_WORDS[state]}</p>}
    </div>
  );
};

export default LivePicture;
