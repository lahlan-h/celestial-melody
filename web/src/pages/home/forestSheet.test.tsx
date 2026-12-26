import { act } from "react";
import { afterEach, beforeEach, expect, test } from "vitest";

import { applyPatch } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { Settings, SettingsPatch } from "../../api/types";
import { clearResources } from "../../api/useResource";
import Messages from "../../components/Messages";
import SheetHost from "../../components/SheetHost";
import { closeSheets, openSheet } from "../../router/sheets";
import { click, fakeDisplay, render, settle } from "../../test/setup";
import ForestSheet from "./sheets/forest";

const FULL = "The display's memory card is full.";

const open = async (forest: Partial<Settings["forest"]> = {}, isFull = false) => {
  let settings = {
    forest: {
      background: "moonlit-hollow",
      clock_shown: true,
      clock_position: "bottom",
      clock_size: "medium",
      clock_color: "cream",
      clock_seconds: false,
      clock_date: false,
      ...forest,
    },
  } as unknown as Settings;
  const requests = fakeDisplay(({ method, path, body }) => {
    if (path === "/api/status") return { body: { time: { now: "2026-12-10T12:00:00+11:00" } } };
    if (path === "/api/forests") return { body: { backgrounds: ["moonlit-hollow", "ferny-brook"] } };
    if (method === "PATCH" && isFull) return { status: 507, body: { error: FULL } };
    if (method === "PATCH") settings = applyPatch(settings, body as SettingsPatch);
    return { body: settings };
  });
  await render(
    <StatusProvider>
      <SheetHost findSheet={() => ForestSheet} />
      <Messages />
    </StatusProvider>,
  );
  await act(async () => openSheet("forest"));
  await settle();
  return () => requests.filter(({ method }) => method === "PATCH").map(({ body }) => body);
};

const findGroup = (label: string) => document.querySelector(`[role="group"][aria-label="${label}"]`);
const readChosen = (label: string) => {
  const chosen = findGroup(label)!.querySelectorAll('[aria-pressed="true"]');
  return [...chosen].map((each) => each.getAttribute("aria-label") ?? each.textContent);
};
const readSwitches = () =>
  [...document.querySelectorAll('[role="switch"]')].map((each) => each.getAttribute("aria-label"));

beforeEach(() => clearResources());

afterEach(async () => {
  closeSheets();
  // The browser's history takes a moment
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 20))));
});

test("each background is offered by its title and its picture, and a tap chooses it", async () => {
  const sent = await open();
  const pictures = [...findGroup("Which background")!.querySelectorAll("button")];
  expect(pictures.map(({ textContent }) => textContent)).toEqual(["Moonlit hollow", "Ferny brook"]);
  expect(pictures[1]!.querySelector("img")!.getAttribute("src")).toBe("/api/art/forests/ferny-brook");
  expect(readChosen("Which background")).toEqual(["Moonlit hollow"]);
  await click("Ferny brook");
  await settle();
  expect(readChosen("Which background")).toEqual(["Ferny brook"]);
  expect(sent()).toEqual([{ forest: { background: "ferny-brook" } }]);
});

test("the panel's picture is asked for anew once the display has another forest", async () => {
  await open();
  const readPicture = () => document.querySelector('img[src^="/api/art/screens/forest"]')!.getAttribute("src");
  const before = readPicture();
  // The version is the moment of the change, to the millisecond
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 5))));
  await click("Ferny brook");
  await settle();
  expect(readPicture()).not.toBe(before);
});

test("a forest that is no longer offered is not marked, and another can be chosen", async () => {
  const sent = await open({ background: "felled-wood" });
  expect(readChosen("Which background")).toEqual([]);
  await click("Moonlit hollow");
  await settle();
  expect(readChosen("Which background")).toEqual(["Moonlit hollow"]);
  expect(sent()).toEqual([{ forest: { background: "moonlit-hollow" } }]);
});

test("the clock can stand in nine places, in the order they have on the panel", async () => {
  const sent = await open();
  const places = [...findGroup("Where the clock stands")!.querySelectorAll("button")];
  expect(places.map((place) => place.getAttribute("aria-label"))).toEqual([
    "Top left", "Top", "Top right", "Left", "Middle", "Right", "Bottom left", "Bottom", "Bottom right",
  ]);
  expect(readChosen("Where the clock stands")).toEqual(["Bottom"]);
  await click("Top right");
  await settle();
  expect(readChosen("Where the clock stands")).toEqual(["Top right"]);
  expect(sent()).toEqual([{ forest: { clock_position: "top-right" } }]);
});

test("the clock's size, colour, seconds and date are each changed alone", async () => {
  const sent = await open();
  const size = document.querySelector("select")!;
  expect([...size.options].map(({ text }) => text)).toEqual(["Small", "Medium", "Large"]);
  await act(async () => {
    size.value = "large";
    size.dispatchEvent(new Event("change", { bubbles: true }));
  });
  expect(findGroup("Colour")!.querySelectorAll("button")).toHaveLength(8);
  await click("Aqua");
  await click("Show seconds");
  await click("Show the date");
  await settle();
  expect(readChosen("Colour")).toEqual(["Aqua"]);
  expect(sent()).toEqual([
    { forest: { clock_size: "large" } },
    { forest: { clock_color: "aqua" } },
    { forest: { clock_seconds: true } },
    { forest: { clock_date: true } },
  ]);
});

test("without its clock the forest offers only the backgrounds, and the clock comes back as it was", async () => {
  const sent = await open({ clock_position: "top" });
  await click("Show the clock");
  await settle();
  expect(readSwitches()).toEqual(["Show the clock"]);
  expect(document.querySelector("select")).toBeNull();
  expect(findGroup("Colour")).toBeNull();
  expect(findGroup("Where the clock stands")).toBeNull();
  expect(findGroup("Which background")).not.toBeNull();
  await click("Show the clock");
  await settle();
  expect(readChosen("Where the clock stands")).toEqual(["Top"]);
  expect(sent()).toEqual([{ forest: { clock_shown: false } }, { forest: { clock_shown: true } }]);
});

test("a change that the display refuses goes back, and it says why", async () => {
  await open({}, true);
  await click("Rose");
  await settle();
  expect(readChosen("Colour")).toEqual(["Cream"]);
  expect(document.body.textContent).toContain(FULL);
});
