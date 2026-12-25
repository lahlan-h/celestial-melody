import type { ReactNode } from "react";

import type { Resource } from "../api/useResource";
import Actions from "./Actions";
import Note from "./Note";
import Placeholder from "./Placeholder";
import PrimaryButton from "./PrimaryButton";
import Sentence from "./Sentence";
import TextButton from "./TextButton";

interface WhenLoadedProps<T> {
  resource: Pick<Resource<T>, "data" | "error" | "isRefreshing" | "refresh">;
  /** What the page says when it cannot be loaded, such as "Your albums couldn't be loaded." */
  failure: string;
  /** A Placeholder the size of what is coming. A page need not give one for its sentence. */
  placeholder?: ReactNode;
  /** On a sheet, or beside something that is there: the failure is then a quiet line and not the page's sentence. */
  isPart?: boolean;
  children: (data: T) => ReactNode;
}

/**
 * Shows something loaded from the display: a placeholder, then the thing itself, or why it could not be loaded.
 * Once there is something to show it stays, even when a later refresh fails.
 */
const WhenLoaded = <T,>({ resource, failure, placeholder, isPart = false, children }: WhenLoadedProps<T>) => {
  const { data, error, isRefreshing, refresh } = resource;
  if (data !== undefined) return <>{children(data)}</>;
  if (error) {
    const retry = { text: "Try again", busyText: "Trying…", isBusy: isRefreshing, action: () => void refresh() };
    return isPart ? (
      <>
        <Note>
          {failure} {error.message}
        </Note>
        <TextButton {...retry} />
      </>
    ) : (
      <>
        <Sentence>{failure}</Sentence>
        <Note>{error.message}</Note>
        <Actions>
          <PrimaryButton {...retry} />
        </Actions>
      </>
    );
  }
  return (
    <>
      <span className="visually-hidden" role="status">
        Loading…
      </span>
      {!isPart && <Placeholder kind="sentence" />}
      {placeholder}
    </>
  );
};

export default WhenLoaded;
