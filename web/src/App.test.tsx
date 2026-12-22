import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { fakeDisplay, fakePhoneTheme, render, settle, submit, type } from "./test/setup";
import App from "./App";
import { clearResources } from "./api/useResource";
import { ThemeProvider } from "./theme/useTheme";

// The pages have their own tests; what matters here is which of them the gates let through
vi.mock("./Shell", async () => {
  const { useState } = await import("react");
  const { get } = await import("./api/client");
  return {
    default: () => {
      const [draft, setDraft] = useState("");
      return (
        <>
          <h1>The pages</h1>
          <input aria-label="Draft" value={draft} onChange={(event) => setDraft(event.target.value)} />
          <button onClick={() => void get("/api/status").catch(() => {})}>ask</button>
        </>
      );
    },
  };
});

const SESSION = { version: "0.4.0", dev: false, setup: "done", locked: false, pin_set: true };

const renderApp = async () => {
  fakePhoneTheme(false);
  await render(
    <ThemeProvider>
      <App />
    </ThemeProvider>,
  );
  await settle();
};

const isShown = (heading: string) =>
  [...document.querySelectorAll("h1")].some(
    (each) => each.textContent === heading && !isHidden(each),
  );

const isHidden = (element: HTMLElement | null): boolean =>
  element !== null && (element.style.display === "none" || isHidden(element.parentElement));

const ask = async () => {
  [...document.querySelectorAll("button")].find((each) => each.textContent === "ask")!.click();
  await settle();
  await settle();
};

beforeEach(() => clearResources());

test("an unlocked display that is set up shows the pages", async () => {
  fakeDisplay(() => ({ body: SESSION }));
  await renderApp();
  expect(isShown("The pages")).toBe(true);
});

test("a request that finds the display locked brings the PIN page, and the right PIN opens the pages", async () => {
  let locked = false;
  fakeDisplay(({ path, body }) => {
    if (path === "/api/session") return { body: { ...SESSION, locked } };
    if (path !== "/api/unlock") return { status: 401, body: { error: "locked" } };
    if ((body as { pin: string }).pin !== "1234") {
      return { status: 401, body: { error: "That PIN isn't right. Try again." } };
    }
    locked = false;
    return {};
  });
  await renderApp();
  locked = true;
  await ask();
  expect(isShown("Enter the PIN to use the display.")).toBe(true);

  await type("PIN", "0000");
  await submit();
  await settle();
  expect(document.querySelector('[role="alert"]')!.textContent).toBe("That PIN isn't right. Try again.");

  await type("PIN", "1234");
  await submit();
  await settle();
  expect(isShown("The pages")).toBe(true);
});

test("too many wrong PINs lock the page for as long as the display says", async () => {
  fakeDisplay(({ path }) =>
    path === "/api/session"
      ? { body: { ...SESSION, locked: true } }
      : {
          status: 429,
          body: { error: "Too many wrong PINs. Wait a minute, then try again.", retry_after_seconds: 42 },
        },
  );
  await renderApp();
  await type("PIN", "0000");
  await submit();
  await settle();
  const button = document.querySelector<HTMLButtonElement>('button[type="submit"]')!;
  expect(button.textContent).toBe("Try again in 42 s");
  expect(button.disabled).toBe(true);
});

test("a phone that slept through the wait can try again at once", async () => {
  vi.useFakeTimers();
  fakeDisplay(({ path }) =>
    path === "/api/session"
      ? { body: { ...SESSION, locked: true } }
      : { status: 429, body: { error: "Too many wrong PINs.", retry_after_seconds: 3_541 } },
  );
  const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
  fakePhoneTheme(false);
  await render(
    <ThemeProvider>
      <App />
    </ThemeProvider>,
  );
  await pass(0);
  await type("PIN", "0000");
  await submit();
  await pass(0);
  const button = () => document.querySelector('button[type="submit"]')!.textContent;
  expect(button()).toBe("Try again in 60 min");
  // Asleep, the phone runs no timers while its clock goes on
  vi.setSystemTime(Date.now() + 3_600_000);
  await pass(1_000);
  expect(button()).toBe("Unlock");
});

test("the PIN page notices that the PIN is gone, and stays as it is while the display is silent", async () => {
  vi.useFakeTimers();
  let answer: Parameters<typeof fakeDisplay>[0] = () => ({ body: { ...SESSION, locked: true } });
  fakeDisplay((request) => answer(request));
  const pass = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));
  fakePhoneTheme(false);
  await render(
    <ThemeProvider>
      <App />
    </ThemeProvider>,
  );
  await pass(0);
  await type("PIN", "12");
  answer = () => "unreachable";
  await pass(10_000);
  expect(document.querySelector("input")!.value).toBe("12");

  answer = () => ({ body: { ...SESSION, pin_set: false } });
  await pass(3_000);
  expect(isShown("The pages")).toBe(true);
});

test("a phone that falls off the setup Wi-Fi is told which one to join", async () => {
  let isReachable = true;
  fakeDisplay(() => (isReachable ? { body: { ...SESSION, setup: "needed" } } : "unreachable"));
  await renderApp();
  await type("Home Wi‑Fi name", "attic");
  isReachable = false;
  await vi.waitFor(() => expect(isShown("Couldn't reach the display.")).toBe(true), { timeout: 5_000 });
  expect(document.body.textContent).toContain("Your phone may have left the display's own Wi‑Fi. Join it again");
  expect(document.querySelector("input")!.value).toBe("attic");
});

test("a long wait is told in minutes", async () => {
  fakeDisplay(({ path }) =>
    path === "/api/session"
      ? { body: { ...SESSION, locked: true } }
      : {
          status: 429,
          body: { error: "Too many wrong PINs. Wait 60 minutes, then try again.", retry_after_seconds: 3_541 },
        },
  );
  await renderApp();
  await type("PIN", "0000");
  await submit();
  await settle();
  expect(document.querySelector('button[type="submit"]')!.textContent).toBe("Try again in 60 min");
});

test("the PIN page says what to do about a forgotten PIN", async () => {
  fakeDisplay(() => ({ body: { ...SESSION, locked: true } }));
  await renderApp();
  const help = document.querySelector("details")!;
  expect(help.open).toBe(false);
  expect(help.querySelector("summary")!.textContent).toBe("Forgot your PIN?");
  expect(help.querySelectorAll("li")).toHaveLength(6);
  // The way in for a phone that cannot scan, and for a display that is off
  expect(help.textContent).toContain("choose the Wi‑Fi named above it");
  expect(help.textContent).toContain("type the 16 capitals without spaces");
  expect(help.textContent).toContain("open 10.42.0.1 in your browser");
  expect(help.textContent).toContain("stays dark: unplug it and plug it back in");
  // A display that hears nothing from the phone for five minutes goes back to the saved network
  expect(help.textContent).toContain("keep your phone awake with the setup page open");
});

test("a display out of reach covers the pages, and what was typed is there when it is back", async () => {
  let isReachable = true;
  fakeDisplay(() => (isReachable ? { body: SESSION } : "unreachable"));
  await renderApp();
  await type("Draft", "half a name");

  isReachable = false;
  await ask();
  expect(isShown("Couldn't reach the display.")).toBe(true);
  expect(isShown("The pages")).toBe(false);

  // Without a tap: the page keeps asking by itself
  isReachable = true;
  await vi.waitFor(() => expect(isShown("The pages")).toBe(true), { timeout: 5_000 });
  expect(document.querySelector("input")!.value).toBe("half a name");
});

test("one lost request does not cover the pages", async () => {
  fakeDisplay(({ path }) => (path === "/api/session" ? { body: SESSION } : "unreachable"));
  await renderApp();
  await ask();
  expect(isShown("The pages")).toBe(true);
});
