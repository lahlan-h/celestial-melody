import { act } from "react";
import type { ComponentType } from "react";
import { afterEach, expect, test, vi } from "vitest";

import { closeSheets, openSheet } from "../router/sheets";
import type { SheetProps } from "../sheets";
import { click, render } from "../test/setup";
import Sheet from "./Sheet";
import SheetHost from "./SheetHost";

const SHEETS: Record<string, ComponentType<SheetProps>> = {
  albums: () => (
    <Sheet title="Albums">
      <button onClick={() => openSheet("album", { id: "summer" })}>Open Summer</button>
    </Sheet>
  ),
  album: ({ details }) => <Sheet title={`Album ${details.id}`}>14 photos</Sheet>,
};

const renderPage = () =>
  render(
    <>
      <button onClick={() => openSheet("albums")}>Choose albums</button>
      <SheetHost findSheet={(name) => SHEETS[name]} />
    </>,
  );

const dialog = () => document.querySelector<HTMLElement>("[role=dialog]")!;
const title = () => document.getElementById(dialog().getAttribute("aria-labelledby") ?? "")?.textContent;
const isOpen = () => dialog().dataset.open === "true";

/** Does something that goes back in the browser's history, which the browser takes a moment for. */
const andArrive = (goBack: () => unknown) =>
  act(async () => {
    const arrived = new Promise((resolve) => window.addEventListener("popstate", resolve, { once: true }));
    await goBack();
    await arrived;
  });

const focusAndClick = async (text: string) => {
  const button = [...document.querySelectorAll("button")].find((each) => each.textContent === text)!;
  button.focus();
  await act(async () => button.click());
  return button;
};

afterEach(async () => {
  closeSheets();
  await new Promise((resolve) => setTimeout(resolve, 20));
});

test("a sheet takes the focus and gives it back to what opened it", async () => {
  await renderPage();
  const opener = await focusAndClick("Choose albums");
  expect([isOpen(), title(), document.activeElement]).toEqual([true, "Albums", dialog()]);

  await andArrive(() => document.dispatchEvent(new KeyboardEvent("keydown", { key: "Escape" })));
  expect([isOpen(), document.activeElement]).toEqual([false, opener]);
});

test("the phone's Back leads from a sheet to the one it was opened from, and Done closes them all", async () => {
  await renderPage();
  await focusAndClick("Choose albums");
  await focusAndClick("Open Summer");
  expect(title()).toBe("Album summer");

  await andArrive(() => window.history.back());
  expect([isOpen(), title()]).toEqual([true, "Albums"]);

  await focusAndClick("Open Summer");
  await andArrive(() => {
    [...document.querySelectorAll("button")].findLast((each) => each.textContent === "Done")!.click();
  });
  expect(isOpen()).toBe(false);
});

test("a name that no sheet has closes again", async () => {
  vi.spyOn(console, "error").mockImplementation(() => {});
  await renderPage();
  await andArrive(() => openSheet("gone"));
  expect(isOpen()).toBe(false);
  await click("Choose albums");
  expect(title()).toBe("Albums");
});
