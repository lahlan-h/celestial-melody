import { useEffect, useState, useSyncExternalStore } from "react";

import { dropFailure, messageStore, takeBack } from "../messages";
import styles from "./Messages.module.css";

/** The one message there is, above the dial. Rendered once, by App. */
const Messages = () => {
  const message = useSyncExternalStore(messageStore.subscribe, messageStore.read);
  // Its words are still to be seen while it fades away
  const [lastMessage, setLastMessage] = useState(message);
  if (message !== null && message !== lastMessage) setLastMessage(message);

  // It lies over the page for long enough to be in the way
  useEffect(() => {
    document.addEventListener("pointerdown", dropFailure);
    return () => document.removeEventListener("pointerdown", dropFailure);
  }, []);

  return (
    <>
      <p className="visually-hidden" role="status">
        {message?.text}
      </p>
      <div className={styles.message} data-shown={message !== null}>
        <span className={styles.words} aria-hidden="true">
          {lastMessage?.text}
        </span>
        {lastMessage?.undo && (
          <button type="button" className={styles.undo} onClick={() => takeBack(lastMessage)}>
            Undo
          </button>
        )}
      </div>
    </>
  );
};

export default Messages;
