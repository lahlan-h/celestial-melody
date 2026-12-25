import styles from "./PictureButton.module.css";

interface PictureButtonProps {
  name: string;
  /** The panel's own picture of it: toScreenPicture's, toForestPicture's or toWidgetPicture's address. */
  src: string;
  /** "screen" is square with its name below, and "widget" small with its name beside it. */
  shape: "screen" | "widget";
  isChosen: boolean;
  /** Also called for the one that is chosen already: tapping it can still mean "show this now". */
  action: () => void;
  disabled?: boolean;
}

/** One of several things to choose from, by its picture. Put them in an element with role="group" and a label. */
const PictureButton = ({ name, src, shape, isChosen, action, disabled = false }: PictureButtonProps) => (
  <button type="button" className={styles[shape]} aria-pressed={isChosen} disabled={disabled} onClick={action}>
    <img className={styles.picture} src={src} alt="" draggable={false} />
    {name}
  </button>
);

export default PictureButton;
