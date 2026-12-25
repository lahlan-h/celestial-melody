import { act } from "react";
import type { ReactNode } from "react";
import { createRoot, type Root } from "react-dom/client";
import { afterEach, vi } from "vitest";

(globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;

// What a browser has and jsdom does not. Nothing moves in a test, and nothing has a size.
Element.prototype.animate = () => ({ cancel: () => {}, finish: () => {} }) as unknown as Animation;
Element.prototype.getAnimations = () => [];
Element.prototype.setPointerCapture = () => {};
window.scrollTo = () => {};
window.matchMedia = (query) =>
  ({ media: query, matches: false, addEventListener: () => {}, removeEventListener: () => {} }) as unknown as MediaQueryList;
// A pen that draws nothing: whatever it is asked for is another function or a gradient that takes any colour
const pen: object = new Proxy(() => pen, { get: () => pen, set: () => true });
HTMLCanvasElement.prototype.getContext = (() => pen) as unknown as HTMLCanvasElement["getContext"];
globalThis.ImageData ??= class {
  readonly data: Uint8ClampedArray;
  constructor(width: number, height: number) {
    this.data = new Uint8ClampedArray(width * height * 4);
  }
} as unknown as typeof ImageData;
globalThis.ResizeObserver = class {
  observe() {}
  unobserve() {}
  disconnect() {}
};

let root: Root | null = null;

/** Renders into the document. The page is taken away again after the test. */
export const render = async (element: ReactNode) => {
  const container = document.createElement("div");
  document.body.append(container);
  root = createRoot(container);
  await act(async () => root!.render(element));
};

/** Lets everything that is waiting for an answer have it. */
export const settle = () => act(async () => void (await new Promise((resolve) => setTimeout(resolve, 0))));

export const click = (text: string) =>
  act(async () => {
    const control = [...document.querySelectorAll<HTMLElement>("button, a")].find(
      (each) => each.textContent === text || each.getAttribute("aria-label") === text,
    );
    if (!control) throw new Error(`there is nothing called ${text}`);
    control.click();
  });

export const type = (label: string, value: string) =>
  act(async () => {
    const input = [...document.querySelectorAll("input")].find(
      (each) => each.getAttribute("aria-label") === label || each.labels?.[0]?.firstChild?.textContent === label,
    );
    if (!input) throw new Error(`there is no box called ${label}`);
    // React listens for the browser's own setter
    Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, "value")!.set!.call(input, value);
    input.dispatchEvent(new Event("input", { bubbles: true }));
  });

export const submit = () =>
  act(async () => void document.querySelector("form")!.dispatchEvent(new Event("submit", { bubbles: true, cancelable: true })));

export interface FakeRequest {
  method: string;
  path: string;
  headers: Record<string, string>;
  body: unknown;
}

type FakeAnswer = { status?: number; body?: unknown } | "unreachable";

/** Answers every fetch with what the function returns, and returns the requests as they come. */
export const fakeDisplay = (answer: (request: FakeRequest) => FakeAnswer): FakeRequest[] => {
  const requests: FakeRequest[] = [];
  vi.stubGlobal("fetch", async (path: string, init: RequestInit) => {
    const request = {
      method: init.method ?? "GET",
      path,
      headers: (init.headers ?? {}) as Record<string, string>,
      body: typeof init.body === "string" ? JSON.parse(init.body) : init.body,
    };
    requests.push(request);
    const answered = answer(request);
    if (answered === "unreachable") throw new TypeError("Failed to fetch");
    const { status = 200, body = {} } = answered;
    return new Response(status === 204 ? null : JSON.stringify(body), { status });
  });
  return requests;
};

/** Sets what the phone prefers, and returns the way to change it while the page is open. */
export const fakePhoneTheme = (isDark: boolean) => {
  const listeners = new Set<() => void>();
  const query = {
    matches: isDark,
    addEventListener: (_: string, listener: () => void) => listeners.add(listener),
    removeEventListener: (_: string, listener: () => void) => listeners.delete(listener),
  };
  vi.stubGlobal("matchMedia", () => query);
  return (nowDark: boolean) =>
    act(async () => {
      query.matches = nowDark;
      listeners.forEach((listener) => listener());
    });
};

afterEach(async () => {
  await act(async () => root?.unmount());
  root = null;
  document.body.replaceChildren();
  localStorage.clear();
  sessionStorage.clear();
  window.history.replaceState(null, "", "#/");
  vi.unstubAllGlobals();
  vi.useRealTimers();
});
