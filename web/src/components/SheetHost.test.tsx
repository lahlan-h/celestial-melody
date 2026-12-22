import { act, Activity, useState } from "react";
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

const shade = () => dialog().previousElementSibling as HTMLElement;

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

test("a sheet that comes back from behind another page has the focus again", async () => {
  const Page = () => {
    const [isAway, setIsAway] = useState(false);
    return (
      <>
        <button onClick={() => setIsAway(!isAway)}>Lose or find the display</button>
        <Activity mode={isAway ? "hidden" : "visible"}>
          <SheetHost findSheet={(name) => SHEETS[name]} />
        </Activity>
      </>
    );
  };
  await render(<Page />);
  await act(async () => openSheet("albums"));
  await focusAndClick("Lose or find the display");
  await focusAndClick("Lose or find the display");
  expect(document.activeElement).toBe(dialog());
});

test("the second tap of a double tap does not close the sheet that the first one opened", async () => {
  const now = vi.spyOn(performance, "now").mockReturnValue(10_000);
  await renderPage();
  await focusAndClick("Choose albums");
  now.mockReturnValue(10_200);
  await act(async () => shade().click());
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 20))));
  expect(isOpen()).toBe(true);

  now.mockReturnValue(10_600);
  await andArrive(() => shade().click());
  expect(isOpen()).toBe(false);
  now.mockRestore();
});

test("the shade catches taps until the sheet has slid away", async () => {
  await renderPage();
  expect(shade().dataset.present).toBe("false");
  await focusAndClick("Choose albums");
  await andArrive(closeSheets);
  expect([isOpen(), shade().dataset.present]).toEqual([false, "true"]);
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 400))));
  expect(shade().dataset.present).toBe("false");
});
