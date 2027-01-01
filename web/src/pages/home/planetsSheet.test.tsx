import { act } from "react";
import { afterEach, beforeEach, expect, test } from "vitest";

import { applyPatch } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { CountdownCorner, PlanetsView, Settings, SettingsPatch } from "../../api/types";
import { clearResources } from "../../api/useResource";
import SheetHost from "../../components/SheetHost";
import { closeSheets, openSheet } from "../../router/sheets";
import { click, fakeDisplay, render, settle } from "../../test/setup";
import PlanetsSheet from "./sheets/planets";

const open = async (
  isOffered: boolean,
  countdown: CountdownCorner = "none",
  view: PlanetsView = "planets",
  target: number | null = null,
) => {
  let settings = {
    planets: { view, orbits: true, trails: false, corners: ["date", "none", "weather", "none"], book_corners: ["none", "none", "none", "none"], christmas_countdown: countdown },
    weather: { place: { name: "Hobart" }, units: "celsius" },
  } as unknown as Settings;
  const requests = fakeDisplay(({ method, path, body }) => {
    if (path === "/api/status") {
      return { body: { time: { now: "2026-12-10T12:00:00+11:00" }, display: { christmas_countdown_offered: isOffered } } };
    }
    if (path === "/api/books") return { body: { year: 2026, target, read: [], reading: [], planned: [], years: [] } };
    if (method === "PATCH") settings = applyPatch(settings, body as SettingsPatch);
    return { body: settings };
  });
  await render(
    <StatusProvider>
      <SheetHost findSheet={() => PlanetsSheet} />
    </StatusProvider>,
  );
  await act(async () => openSheet("planets"));
  await settle();
  return () => requests.filter(({ method }) => method === "PATCH").map(({ body }) => body);
};

const findSelect = (name: string) =>
  [...document.querySelectorAll("select")].find((select) => select.labels![0]!.textContent!.includes(name)) ?? null;
const findCountdown = () => findSelect("Christmas countdown");
const findView = () => findSelect("In the middle");
const choose = (corner: CountdownCorner) =>
  act(async () => {
    findCountdown()!.value = corner;
    findCountdown()!.dispatchEvent(new Event("change", { bubbles: true }));
  });
const readCorners = () =>
  [...document.querySelectorAll('[aria-label="Which corner"] button')].map((each) => each.getAttribute("aria-label"));

beforeEach(() => clearResources());

afterEach(async () => {
  closeSheets();
  // The browser's history takes a moment
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 20))));
});

test.each(["none", "top-left"] as const)("outside its days there is no countdown, with %s kept", async (countdown) => {
  await open(false, countdown);
  expect(document.body.textContent).toContain("Show orbits");
  expect(findCountdown()).toBeNull();
  expect(document.body.textContent).not.toContain("Christmas");
  expect(readCorners()[0]).toBe("Top left: Date");
});

test("in its days the countdown is offered, says what it stands in place of, and is off until it is chosen", async () => {
  await open(true);
  expect(findCountdown()!.labels![0]!.textContent).toContain("Christmas countdown");
  expect(document.body.textContent).toContain("In place of what that corner shows, until 24 December");
  expect(findCountdown()!.value).toBe("none");
  expect([...findCountdown()!.options].map(({ text }) => text)).toEqual([
    "Off", "Top left", "Top right", "Bottom left", "Bottom right",
  ]);
  expect(readCorners()).toEqual(["Top left: Date", "Top right: Empty", "Bottom left: Weather", "Bottom right: Empty"]);
});

test("the countdown can stand in each corner and be taken off again, and the corners keep what they hold", async () => {
  const sent = await open(true);
  const corners = ["top-left", "top-right", "bottom-left", "bottom-right", "none"] as const;
  for (const corner of corners) {
    await choose(corner);
    await settle();
    expect(findCountdown()!.value).toBe(corner);
  }
  expect(sent()).toEqual(corners.map((corner) => ({ planets: { christmas_countdown: corner } })));
});

test("a corner that counts says so, and is not marked as empty", async () => {
  await open(true, "bottom-right");
  expect(findCountdown()!.value).toBe("bottom-right");
  expect(readCorners()).toEqual([
    "Top left: Date", "Top right: Empty", "Bottom left: Weather", "Bottom right: Christmas countdown",
  ]);
  const marks = [...document.querySelectorAll('[aria-label="Which corner"] button')].map((each) => each.textContent);
  expect(marks).toEqual(["", "+", "", ""]);
});

test("the planets are in the middle until the galaxy is chosen, and either can be", async () => {
  const sent = await open(false);
  expect(findView()!.value).toBe("planets");
  expect([...findView()!.options].map(({ text }) => text)).toEqual(["The planets", "The galaxy"]);
  for (const view of ["galaxy", "planets"] as const) {
    await act(async () => {
      findView()!.value = view;
      findView()!.dispatchEvent(new Event("change", { bubbles: true }));
    });
    await settle();
    expect(findView()!.value).toBe(view);
  }
  expect(sent()).toEqual([{ planets: { view: "galaxy" } }, { planets: { view: "planets" } }]);
});

test("round the galaxy there are corners and the countdown, and neither orbits nor trails to show", async () => {
  await open(true, "top-left", "galaxy");
  expect(findView()!.value).toBe("galaxy");
  expect(document.body.textContent).not.toContain("Show orbits");
  expect(document.body.textContent).not.toContain("Show trails");
  expect(findCountdown()!.value).toBe("top-left");
  expect(readCorners()[0]).toBe("Top left: Christmas countdown");
});

const findWidget = (name: string) =>
  [...document.querySelectorAll<HTMLButtonElement>('[aria-label="What the top left shows"] button')].find(
    ({ textContent }) => textContent === name,
  )!;

test.each([
  ["planets", "Books read", "books-read"],
  ["planets", "Target read", "books-target"],
  ["planets", "Books to go", "books-left"],
  ["galaxy", "Books read", "books-read"],
  ["galaxy", "Target read", "books-target"],
  ["galaxy", "Books to go", "books-left"],
] as const)("round the %s a corner can show %s, and keeps what it held for when it does not", async (view, name, widget) => {
  const sent = await open(false, "none", view, 24);
  await click(name);
  await settle();
  expect(sent()).toEqual([
    { planets: { corners: ["date", "none", "weather", "none"], book_corners: [widget, "none", "none", "none"] } },
  ]);
  expect(readCorners()[0]).toBe(`Top left: ${name}`);
});

test("without a target only the number of books can be counted, and the way to a target is there", async () => {
  await open(false);
  expect(["Books read", "Target read", "Books to go"].map((name) => findWidget(name).disabled)).toEqual([false, true, true]);
  expect(document.body.textContent).toContain("stay blank until the year has a target.");
});
