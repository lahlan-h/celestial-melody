import { useState } from "react";

import { toApiError } from "../api/client";
import Actions from "./Actions";
import styles from "./ConfirmSheet.module.css";
import Note from "./Note";
import Problem from "./Problem";
import Sheet, { useLeaveSheet } from "./Sheet";
import TextButton from "./TextButton";

interface ConfirmSheetProps {
  /** The question, such as "Delete Summer?". */
  title: string;
  /** What will happen, and what will not. */
  text: string;
  /** The verb of the question, such as "Delete". Never "OK" or "Yes". */
  confirmText: string;
  /** Such as "Deleting…". */
  busyText: string;
  /** The way out, such as "Keep it". */
  keepText?: string;
  /** Does it. If it fails the sheet stays open with the reason. */
  onConfirm: () => Promise<unknown>;
  /** What follows once it is done. Left out, the sheet closes and what it was opened from is there again. */
  onDone?: () => void;
}

/** Asks before something that is hard to take back. */
const ConfirmSheet = ({
  title,
  text,
  confirmText,
  busyText,
  keepText = "Keep it",
  onConfirm,
  onDone,
}: ConfirmSheetProps) => {
  const leave = useLeaveSheet();
  const [isBusy, setIsBusy] = useState(false);
  const [failure, setFailure] = useState("");

  const confirm = async () => {
    setIsBusy(true);
    setFailure("");
    try {
      await onConfirm();
      (onDone ?? leave)();
    } catch (error) {
      setFailure(toApiError(error).message);
      setIsBusy(false);
    }
  };

  return (
    <Sheet title={title} exit="none">
      <Note>{text}</Note>
      <Problem text={failure} />
      <Actions>
        <TextButton text={confirmText} busyText={busyText} isBusy={isBusy} isDanger action={() => void confirm()} />
        <span className={styles.keep}>
          <TextButton text={keepText} disabled={isBusy} action={leave} />
        </span>
      </Actions>
    </Sheet>
  );
};

export default ConfirmSheet;
