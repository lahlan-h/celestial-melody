import lamps from "./Lamps.module.css";

interface LedPictureProps {
  /** A 64 by 64 picture, such as toScreenPicture's. */
  src: string;
  alt: string;
}

/**
 * A picture as the panel shows it, as wide as its place. For lamps that all look alike, give it a width that is a
 * whole number of screen pixels for each of the 64, such as 256 or 192.
 */
const LedPicture = ({ src, alt }: LedPictureProps) => (
  <span className={lamps.lamps}>
    <img className={lamps.picture} src={src} alt={alt} draggable={false} />
  </span>
);

export default LedPicture;
