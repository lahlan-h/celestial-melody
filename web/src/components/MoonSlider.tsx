import { useEffect, useId, useLayoutEffect, useRef, useState } from "react";
import type { PointerEvent } from "react";

import { clamp } from "../clamp";
import { createRocking, REST_TILT } from "../motion/rocking";
import { MOON_RADIUS, traceMoon } from "./tracing";
import styles from "./MoonSlider.module.css";

const LEAST = 1;
const MOST = 100;
/** How far from the ends of the track the Moon's centre stops. */
const INSET = 20;

interface MoonSliderProps {
  label: string;
  /** From 1 to 100. */
  value: number;
  /** Called once the Moon is let go or a key is, not for every step on the way: each call is a save. */
  setValue: (value: number) => void;
  /** Told every step while it is dragged, for a picture that dims with it. */
  onDrag?: (value: number) => void;
  disabled?: boolean;
}

/** The brightness of the display: a Moon on a track, whose phase is the value. */
const MoonSlider = ({ label, value, setValue, onDrag, disabled = false }: MoonSliderProps) => {
  const id = useId();
  const slide = useRef<HTMLDivElement>(null);
  const face = useRef<SVGGElement>(null);
  /** What the finger or the keys have chosen but not let go of. */
  const [held, setHeld] = useState<number | null>(null);
  const isInHand = useRef(false);
  const [width, setWidth] = useState(0);
  const shown = held ?? value;
  const share = shown / MOST;
  const place = INSET + share * (width - 2 * INSET);

  const placeNow = useRef(place);
  const rocking = useRef<ReturnType<typeof createRocking> | null>(null);
  useLayoutEffect(() => {
    placeNow.current = place;
    rocking.current?.push(isInHand.current);
  }, [place]);

  useLayoutEffect(() => {
    const element = slide.current!;
    const measure = () => setWidth(element.clientWidth);
    measure();
    const resizing = new ResizeObserver(measure);
    resizing.observe(element);
    return () => resizing.disconnect();
  }, []);

  useEffect(() => {
    const made = createRocking(
      () => placeNow.current,
      (degrees) => face.current?.setAttribute("transform", `rotate(${degrees.toFixed(2)})`),
    );
    rocking.current = made;
    return () => {
      made.stop();
      rocking.current = null;
    };
  }, []);

  const choose = (next: number) => {
    const chosen = Math.round(clamp(next, LEAST, MOST));
    setHeld(chosen);
    onDrag?.(chosen);
  };

  const letGo = () => {
    isInHand.current = false;
    rocking.current?.push(false);
    if (held === null) return;
    if (held !== value) setValue(held);
    setHeld(null);
  };

  const follow = (event: PointerEvent) => {
    const { left } = slide.current!.getBoundingClientRect();
    choose(((event.clientX - left - INSET) / (width - 2 * INSET)) * MOST);
  };

  return (
    <div>
      <div className={styles.words}>
        <label htmlFor={id}>{label}</label>
        <span className={styles.value}>{shown}%</span>
      </div>
      <div
        ref={slide}
        className={styles.slide}
        data-disabled={disabled}
        onPointerDown={(event) => {
          if (disabled) return;
          event.currentTarget.setPointerCapture(event.pointerId);
          isInHand.current = true;
          follow(event);
        }}
        onPointerMove={(event) => {
          if (isInHand.current) follow(event);
        }}
        onPointerUp={letGo}
        onPointerCancel={letGo}
      >
        <input
          id={id}
          className={styles.range}
          type="range"
          min={LEAST}
          max={MOST}
          value={shown}
          aria-valuetext={`${shown}%`}
          disabled={disabled}
          // The browser's own idea of where a finger is differs a little from the Moon's
          onChange={(event) => !isInHand.current && choose(Number(event.target.value))}
          onKeyUp={letGo}
          onBlur={letGo}
        />
        <div className={styles.track}>
          <div className={styles.filled} style={{ transform: `scaleX(${width === 0 ? 0 : place / width})` }} />
        </div>
        <svg
          className={styles.moon}
          style={{ transform: `translateX(${place}px)` }}
          viewBox="-22 -22 44 44"
          aria-hidden="true"
        >
          <defs>
            <radialGradient id={`${id}-halo`}>
              <stop offset="0.72" stopColor="#ADD8E6" stopOpacity="0.75" />
              <stop offset="1" stopColor="#ADD8E6" stopOpacity="0" />
            </radialGradient>
            <linearGradient id={`${id}-sunlight`} x1="0" x2="1">
              <stop offset="0" stopColor="#ADD8E6" />
              <stop offset="1" stopColor="#FFFFFF" />
            </linearGradient>
            <clipPath id={`${id}-lit`}>
              <path d={traceMoon(share)} />
            </clipPath>
          </defs>
          {/* Nearly full, it begins to shine */}
          <circle r="26" fill={`url(#${id}-halo)`} opacity={Math.max(0, (share - 0.8) / 0.2) ** 2} />
          <circle className={styles.night} r={MOON_RADIUS} />
          <g ref={face} transform={`rotate(${REST_TILT})`}>
            <g clipPath={`url(#${id}-lit)`}>
              <circle r={MOON_RADIUS} fill={`url(#${id}-sunlight)`} />
              <g className={styles.seas}>
                <circle cx="-5" cy="-6" r="4.6" />
                <circle cx="4.5" cy="-7.5" r="2.6" />
                <circle cx="-8" cy="4" r="3" />
                <circle cx="6" cy="5.5" r="3.6" />
                <circle cx="-1" cy="10.5" r="1.8" />
              </g>
            </g>
          </g>
          <circle className={styles.edge} r={MOON_RADIUS} />
        </svg>
      </div>
    </div>
  );
};

export default MoonSlider;
