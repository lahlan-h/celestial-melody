import type { ReactNode } from "react";

import type { Resource } from "../api/useResource";
import ErrorState from "./ErrorState";

interface ResourceViewProps<T> {
  resource: Pick<Resource<T>, "data" | "error" | "isRefreshing" | "refresh">;
  /** Such as "Couldn't load your albums". */
  errorTitle: string;
  /** A Skeleton the size of what is coming. */
  skeleton: ReactNode;
  children: (data: T) => ReactNode;
}

/**
 * Shows something loaded from the display: its skeleton, then the thing itself, or why it could not be loaded.
 * Once there is something to show it stays, even when a later refresh fails.
 */
const ResourceView = <T,>({ resource, errorTitle, skeleton, children }: ResourceViewProps<T>) => {
  const { data, error, isRefreshing, refresh } = resource;
  if (data !== undefined) return <>{children(data)}</>;
  if (error) {
    return (
      <ErrorState title={errorTitle} error={error} retry={() => void refresh()} isRetrying={isRefreshing} />
    );
  }
  return (
    <>
      <span className="visually-hidden" role="status">
        Loading…
      </span>
      {skeleton}
    </>
  );
};

export default ResourceView;
