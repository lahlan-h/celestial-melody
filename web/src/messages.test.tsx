import { act } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { ApiError } from "./api/client";
import Messages from "./components/Messages";
import { dropMessage, messageStore, notify, notifyError } from "./messages";
import { closeSheets, openSheet } from "./router/sheets";
import { click, render } from "./test/setup";

const shown = () => messageStore.read()?.text ?? null;
const pass = (ms: number) => act(async () => vi.advanceTimersByTime(ms));

// Going back in history is the browser's own doing, and takes it a moment
const closeAndWait = async () => {
  await act(async () => {
    const isBack = new Promise((resolve) => window.addEventListener("popstate", resolve, { once: true }));
    closeSheets();
    await isBack;
  });
};

beforeEach(() => vi.useFakeTimers({ toFake: ["setTimeout", "clearTimeout"] }));
afterEach(() => dropMessage());

test("a message goes by itself, and one with a way back stays longer", async () => {
  await render(<Messages />);
  await act(async () => notify("Saved"));
  expect(document.querySelector("[role=status]")!.textContent).toBe("Saved");
  await pass(2_600);
  expect(shown()).toBeNull();

  await act(async () => notify("Summer deleted", () => {}));
  await pass(6_900);
  expect(shown()).toBe("Summer deleted");
  await pass(100);
  expect(shown()).toBeNull();
});

test("Undo is done once, and the message goes with it", async () => {
  const undo = vi.fn();
  await render(<Messages />);
  await act(async () => notify("Summer deleted", undo));
  await click("Undo");
  expect(undo).toHaveBeenCalledOnce();
  expect(shown()).toBeNull();
});

test("one with a way back waits behind a sheet, and nothing else is said meanwhile", async () => {
  await act(async () => notify("Summer deleted", () => {}));
  await act(async () => openSheet("albums"));
  expect(shown()).toBeNull();
  notify("Saved");
  expect(shown()).toBeNull();

  await closeAndWait();
  expect(shown()).toBe("Summer deleted");
});

test("a failure is said over a sheet too, but not that the phone was locked out", async () => {
  await act(async () => openSheet("albums"));
  notifyError(new ApiError("The card is full.", 500));
  expect(shown()).toBe("The card is full.");
  await closeAndWait();
  dropMessage();
  notifyError(new ApiError("locked", 401, { isLocked: true }));
  expect(shown()).toBeNull();
});

test("a failure is out of the way at the next tap, and a way back is not", async () => {
  const tapThePage = () => act(async () => void document.body.dispatchEvent(new Event("pointerdown", { bubbles: true })));
  await render(<Messages />);
  await act(async () => notifyError(new ApiError("The display couldn't save that.", 500)));
  await tapThePage();
  expect(shown()).toBeNull();

  await act(async () => notify("Summer deleted", () => {}));
  await tapThePage();
  expect(shown()).toBe("Summer deleted");
  await click("Undo");
});
