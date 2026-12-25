import { useRef } from "react";

import PrimaryButton from "../../components/PrimaryButton";

interface AddPhotosProps {
  /** Given what was chosen, which is at least one. */
  onChosen: (files: readonly File[]) => void;
  disabled: boolean;
}

/** Opens the phone's own way of choosing photos, from which it offers the camera too where it can. */
const AddPhotos = ({ onChosen, disabled }: AddPhotosProps) => {
  const input = useRef<HTMLInputElement>(null);

  return (
    <>
      <PrimaryButton text="Add photos" action={() => input.current!.click()} disabled={disabled} />
      <input
        ref={input}
        type="file"
        accept="image/*"
        multiple
        hidden
        aria-label="Photos to add"
        onChange={(event) => {
          const files = [...(event.target.files ?? [])];
          // Otherwise choosing the same photo again would not count as a change
          event.target.value = "";
          if (files.length > 0) onChosen(files);
        }}
      />
    </>
  );
};

export default AddPhotos;
