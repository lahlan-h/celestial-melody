import { useRef } from "react";

import { notify } from "../../components/Toasts";
import Button from "../../components/Button";
import { formatCount } from "../../display/format";
import { uploads } from "./upload/uploads";
import styles from "./AddPhotos.module.css";

interface AddPhotosProps {
  albumId: string;
  disabled: boolean;
}

/** Chooses photos from the phone's library, or takes one, and starts them on their way. */
const AddPhotos = ({ albumId, disabled }: AddPhotosProps) => {
  const library = useRef<HTMLInputElement>(null);
  const camera = useRef<HTMLInputElement>(null);

  const add = (input: HTMLInputElement) => {
    const skipped = uploads.add(albumId, [...(input.files ?? [])]);
    // Otherwise choosing the same photo again would not count as a change
    input.value = "";
    if (skipped > 0) notify(`Left out ${formatCount(skipped, "photo")} added already`);
  };

  return (
    <div className={styles.add}>
      <Button text="Add photos" action={() => library.current?.click()} disabled={disabled} />
      <div className={styles.camera}>
        <Button tone="plain" text="Take a photo" action={() => camera.current?.click()} disabled={disabled} />
      </div>
      <input
        ref={library}
        type="file"
        accept="image/*"
        multiple
        hidden
        aria-label="Photos to add"
        onChange={(event) => add(event.target)}
      />
      <input
        ref={camera}
        type="file"
        accept="image/*"
        capture="environment"
        hidden
        aria-label="Photo to take"
        onChange={(event) => add(event.target)}
      />
    </div>
  );
};

export default AddPhotos;
