// Every request to the display goes through here. Failures come out as one ApiError whose message is a
// sentence to show; being locked out or cut off is also told to the gates in App.tsx.

const REQUEST_LIMIT_MS = 15_000;

/** A request that did not work. The message is a sentence for the owner, the display's own where it gave one. */
export class ApiError extends Error {
  /** The HTTP status, or 0 when the display did not answer. */
  readonly status: number;
  /** After a 429: how long the display wants to be left alone. */
  readonly retryAfterSeconds: number | null;
  /** The display wants the PIN before anything else. A wrong PIN is a 401 too, but not this. */
  readonly isLocked: boolean;

  constructor(
    message: string,
    status: number,
    { retryAfterSeconds = null, isLocked = false }: { retryAfterSeconds?: number | null; isLocked?: boolean } = {},
  ) {
    super(message);
    this.name = "ApiError";
    this.status = status;
    this.retryAfterSeconds = retryAfterSeconds;
    this.isLocked = isLocked;
  }

  get isUnreachable(): boolean {
    return this.status === 0;
  }
}

export const toApiError = (error: unknown): ApiError =>
  error instanceof ApiError
    ? error
    : new ApiError("Something went wrong on this page. Load it again.", -1);

type Trouble = "locked" | "unreachable";
const troubleListeners = new Set<(trouble: Trouble) => void>();

/** Tells the listener whenever a request finds the display locked or out of reach. Returns the way to stop. */
export const onTrouble = (listener: (trouble: Trouble) => void): (() => void) => {
  troubleListeners.add(listener);
  return () => troubleListeners.delete(listener);
};

const report = (trouble: Trouble) => troubleListeners.forEach((listener) => listener(trouble));

export type Method = "POST" | "PUT" | "PATCH" | "DELETE";
export type SavingState = "idle" | "saving" | "saved";

const savingListeners = new Set<() => void>();
let unfinishedChanges = 0;
let savingState: SavingState = "idle";

/** What the header says about the changes being sent. */
export const savingStore = {
  read: () => savingState,
  subscribe: (listener: () => void) => {
    savingListeners.add(listener);
    return () => savingListeners.delete(listener);
  },
};

const setSavingState = (state: SavingState) => {
  savingState = state;
  savingListeners.forEach((listener) => listener());
};

const announce = async <T>(change: Promise<T>): Promise<T> => {
  unfinishedChanges++;
  setSavingState("saving");
  try {
    const answer = await change;
    if (--unfinishedChanges === 0) setSavingState("saved");
    return answer;
  } catch (error) {
    if (--unfinishedChanges === 0) setSavingState("idle");
    throw error;
  }
};

const readJSON = async (response: Response): Promise<unknown> => {
  const text = await response.text();
  if (text === "") return {};
  return JSON.parse(text);
};

const toRefusal = async (response: Response): Promise<ApiError> => {
  const body = (await readJSON(response).catch(() => ({}))) as {
    error?: unknown;
    retry_after_seconds?: unknown;
  };
  const sentence = typeof body?.error === "string" ? body.error : "";
  // The gate's answer is a word for this page, not a sentence for a person
  if (response.status === 401 && (sentence === "locked" || sentence === "")) {
    return new ApiError("The display is locked. Enter your PIN again.", 401, { isLocked: true });
  }
  return new ApiError(
    sentence === "" ? `The display couldn't do that (${response.status}). Try again.` : asSentence(sentence),
    response.status,
    { retryAfterSeconds: typeof body.retry_after_seconds === "number" ? body.retry_after_seconds : null },
  );
};

/** Gives the display's words a capital and a full stop, where they have none. */
export const asSentence = (text: string): string => {
  const capitalised = text.charAt(0).toUpperCase() + text.slice(1);
  return /[.!?]$/.test(capitalised) ? capitalised : `${capitalised}.`;
};

interface RequestOptions {
  signal?: AbortSignal;
}

interface ChangeOptions extends RequestOptions {
  /** Leaves the header alone, for a control that shows its own progress. */
  quiet?: boolean;
  /** For something slow, such as a photo over a weak connection. */
  limitMs?: number;
  /** Lets the change arrive although the page that sent it is gone. */
  keepalive?: boolean;
}

const request = async <T>(
  path: string,
  init: RequestInit,
  limitMs: number,
  signal?: AbortSignal,
): Promise<T> => {
  // By hand, because AbortSignal.any is newer than some phones
  const controller = new AbortController();
  const stop = () => controller.abort();
  const limit = setTimeout(stop, limitMs);
  if (signal?.aborted) stop();
  signal?.addEventListener("abort", stop);

  try {
    const response = await fetch(path, { cache: "no-store", ...init, signal: controller.signal });
    if (!response.ok) throw await toRefusal(response);
    return (await readJSON(response)) as T;
  } catch (error) {
    if (signal?.aborted) throw error;
    if (error instanceof ApiError) {
      if (error.isLocked) report("locked");
      throw error;
    }
    if (error instanceof SyntaxError) {
      throw new ApiError("The display gave an answer this page doesn't understand. Load the page again.", -1);
    }
    report("unreachable");
    throw new ApiError("The display didn't answer. Check your phone is on the same Wi-Fi.", 0);
  } finally {
    clearTimeout(limit);
    signal?.removeEventListener("abort", stop);
  }
};

// The display refuses a change, and a search that sends it to the internet, without this header: a page on another
// site cannot send it
const OWN_HEADER = { "X-Celestial": "1" };

/** Reads something from the display. */
export const get = <T>(path: string, { signal }: RequestOptions = {}): Promise<T> =>
  request<T>(path, { headers: OWN_HEADER }, REQUEST_LIMIT_MS, signal);

/** Changes something on the display. The header says "Saving…" meanwhile, unless the change is quiet. */
export const send = <T>(
  method: Method,
  path: string,
  body: unknown = {},
  { signal, quiet = false, limitMs = REQUEST_LIMIT_MS, keepalive = false }: ChangeOptions = {},
): Promise<T> => {
  const isImage = body instanceof Blob;
  const change = request<T>(
    path,
    {
      method,
      headers: { ...OWN_HEADER, "Content-Type": isImage ? body.type : "application/json" },
      body: isImage ? body : JSON.stringify(body),
      keepalive,
    },
    limitMs,
    signal,
  );
  return quiet ? change : announce(change);
};
