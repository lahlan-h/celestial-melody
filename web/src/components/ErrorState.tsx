import type { ApiError } from "../api/client";
import Button from "./Button";
import EmptyState from "./EmptyState";

interface ErrorStateProps {
  /** What could not be loaded, such as "Couldn't load your albums". */
  title: string;
  error: ApiError;
  retry: () => void;
  isRetrying: boolean;
}

/** Stands where something would be that could not be loaded. */
const ErrorState = ({ title, error, retry, isRetrying }: ErrorStateProps) => (
  <EmptyState title={title} text={error.message}>
    <Button tone="plain" text="Try again" busyText="Trying…" isBusy={isRetrying} action={retry} />
  </EmptyState>
);

export default ErrorState;
