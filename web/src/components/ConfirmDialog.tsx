import { useState } from "react";

import { toApiError } from "../api/client";
import Button from "./Button";
import Dialog from "./Dialog";
import ErrorText from "./ErrorText";
import styles from "./ConfirmDialog.module.css";

interface ConfirmDialogProps {
  /** The question, such as "Delete Summer?". */
  title: string;
  /** What will happen, and whether it can be undone. */
  text: string;
  /** The verb of the question, such as "Delete". Never "OK" or "Yes". */
  confirmText: string;
  /** Such as "Deleting…". */
  busyText: string;
  isDestructive?: boolean;
  /** Does it. If it fails the dialog stays open with the reason. */
  onConfirm: () => Promise<unknown>;
  /** Called when the owner turns it down, and once it is done. */
  onClose: () => void;
}

/** Asks before something that is hard to take back. */
const ConfirmDialog = ({
  title,
  text,
  confirmText,
  busyText,
  isDestructive = false,
  onConfirm,
  onClose,
}: ConfirmDialogProps) => {
  const [isBusy, setIsBusy] = useState(false);
  const [failure, setFailure] = useState("");

  const confirm = async () => {
    setIsBusy(true);
    setFailure("");
    try {
      await onConfirm();
      onClose();
    } catch (error) {
      setFailure(toApiError(error).message);
      setIsBusy(false);
    }
  };

  return (
    <Dialog title={title} onClose={onClose} isBusy={isBusy}>
      <p className={styles.text}>{text}</p>
      {failure && <ErrorText>{failure}</ErrorText>}
      <div className={styles.buttons}>
        <Button tone="plain" text="Cancel" action={onClose} disabled={isBusy} />
        <Button
          tone={isDestructive ? "danger" : "primary"}
          text={confirmText}
          busyText={busyText}
          isBusy={isBusy}
          action={confirm}
        />
      </div>
    </Dialog>
  );
};

export default ConfirmDialog;
