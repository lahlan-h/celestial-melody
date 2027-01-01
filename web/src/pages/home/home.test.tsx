import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { applyPatch } from "../../api/settings";
import { StatusProvider } from "../../api/status";
import type { Album, DisplayStatus, Layout, Settings, SettingsPatch, Spotify } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { click, fakeDisplay, render, settle, type } from "../../test/setup";
import Home from ".";

const SETTINGS = {
  brightness: 60,
  layout: "planets",
  power: "on",
  planets: { view: "planets" },
  clock: { twenty_four_hour: false },
  weather: { place: null, units: "celsius" },
  music: { takes_over: true },
  schedule: { enabled: true, entries: [{ from: "22:30", to: "07:00", show: "off", brightness: 60 }] },
  test_pattern: "",
} as unknown as Settings;

const PLANETS = {
  showing: "planets",
  because: "chosen",
  until: null,
  then: null,
  by_hand: false,
  layout: "planets",
  paused: false,
  photo: null,
  between: "",
  piece: "",
  brightness: 60,
} as unknown as DisplayStatus;

interface Fake {
  display?: Partial<DisplayStatus>;
  settings?: Partial<Settings>;
  /** The display does what it is told, but cannot keep it. */
  isStorageBroken?: boolean;
  albums?: Album[];
  spotify?: Spotify;
}

/** Opens Home on a display that does as it is told, and returns what it was told. */
const open = async ({ display: first = {}, settings: kept = {}, isStorageBroken = false, albums = [], spotify }: Fake) => {
  let settings = { ...SETTINGS, ...kept };
  let display = { ...PLANETS, ...first };
  let shown = display;
  // As on the device, what is asked of the display is seen in its status only after the panel's next frame
  const showLater = (next: DisplayStatus) => {
    display = next;
    setTimeout(() => (shown = next), 300);
  };
  const requests = fakeDisplay(({ method, path, body }) => {
    if (path === "/api/status") {
      return {
        body: {
          display: shown,
          time: { now: "2026-12-22T23:15:00+11:00", synced: true },
          storage: { read_only: false },
          thermal: { stage: "normal" },
          device: { under_voltage: { value: false } },
          network: { online: true, internet: true },
          panel: { connected: true },
          updater: { status: null },
        },
      };
    }
    if (path === "/api/albums") return { body: albums };
    if (path === "/api/spotify") return { body: spotify };
    if (path === "/api/display") {
      const { layout } = body as { layout: Layout };
      settings = { ...settings, layout, power: "on" };
      showLater({ ...PLANETS, showing: layout, layout });
      return { body: shown };
    }
    if (path === "/api/display/special") {
      showLater({ ...display, showing: display.layout, because: "chosen", piece: "" });
      return { body: shown };
    }
    if (path === "/api/display/slideshow") {
      showLater({ ...display, photo: { id: "b", album_id: "2", album_name: "Winter" } });
      return { body: shown };
    }
    if (method !== "PATCH") return { body: settings };
    settings = applyPatch(settings, body as SettingsPatch);
    display = { ...display, brightness: (body as SettingsPatch).brightness ?? display.brightness };
    if (settings.power === "off") showLater({ ...display, showing: "off", because: "power" });
    else showLater({ ...display, showing: display.layout, because: "chosen" });
    return isStorageBroken
      ? { status: 507, body: { error: "The display couldn't save this to its storage." } }
      : { body: settings };
  });
  await render(
    <StatusProvider>
      <Home />
    </StatusProvider>,
  );
  await settle();
  await settle();
  return {
    told: () => requests.filter(({ method }) => method !== "GET").map(({ path, body }) => [path, body]),
    /** The display comes to the end of a piece by itself. */
    endPiece: () => (shown = display = PLANETS),
  };
};

const readSwitch = () => document.querySelector('[role="switch"][aria-label="Display"]')!.getAttribute("aria-checked");
const readSentence = () => document.querySelector("h1")!.textContent;
const findPicture = (name: string) =>
  [...document.querySelectorAll("button[aria-pressed]")].find(({ textContent }) => textContent === name)!;
/** Until the panel has followed and Home has asked it again. */
const followPanel = () => act(async () => void (await new Promise((resolve) => setTimeout(resolve, 500))));

beforeEach(() => {
  clearResources();
  // A live picture on which no frame ever arrives
  vi.stubGlobal("EventSource", class extends EventTarget {
    close() {}
  });
});

test("the switch turns the display off, at once for the owner", async () => {
  const { told } = await open({});
  expect(readSwitch()).toBe("true");
  await click("Display");
  expect(readSwitch()).toBe("false");
  expect(readSentence()).toBe("The display is off.");
  await followPanel();
  expect(told()).toEqual([["/api/settings", { power: "off", test_pattern: "" }]]);
  expect(readSwitch()).toBe("false");
});

test("a display that the schedule has off is shown as off, and can be switched on", async () => {
  const { told } = await open({ display: { showing: "off", because: "schedule" } });
  expect(readSwitch()).toBe("false");
  await click("Display");
  expect(readSwitch()).toBe("true");
  await followPanel();
  expect(told()).toEqual([["/api/settings", { power: "on" }]]);
  expect(readSwitch()).toBe("true");
});

test("a display that is switched on without being able to keep it is shown as on", async () => {
  await open({ display: { showing: "off", because: "power" }, settings: { power: "off" }, isStorageBroken: true });
  expect(readSwitch()).toBe("false");
  await click("Display");
  await followPanel();
  expect(readSwitch()).toBe("true");
});

test("a display that is cooling down is not switched on", async () => {
  const { told } = await open({ display: { showing: "off", because: "heat" } });
  await click("Display");
  await settle();
  expect(told()).toEqual([]);
  expect(readSwitch()).toBe("false");
});

test("a tap on a picture shows that screen and switches the display on", async () => {
  const { told } = await open({ display: { showing: "off", because: "power" }, settings: { power: "off" } });
  await click("Weather");
  expect(findPicture("Weather").getAttribute("aria-pressed")).toBe("true");
  await followPanel();
  expect(told()).toEqual([["/api/display", { layout: "weather" }]]);
  expect(readSwitch()).toBe("true");
  expect(readSentence()).toBe("Choose a place to see its weather here.");
});

test("a test pattern is stopped before another screen is shown", async () => {
  const { told } = await open({ display: { showing: "test", because: "test" }, settings: { test_pattern: "bars" } });
  await click("Weather");
  await followPanel();
  expect(told()).toEqual([
    ["/api/settings", { test_pattern: "" }],
    ["/api/display", { layout: "weather" }],
  ]);
});

const BIRTHDAY = { showing: "special", because: "special", piece: "birthday" } as const;

test("a surprise can be stopped", async () => {
  const { told } = await open({ display: BIRTHDAY });
  expect(readSentence()).toBe("Playing the birthday surprise.");
  await click("Stop the surprise");
  expect(document.querySelector("[aria-busy=true]")!.textContent).toBe("Stopping…");
  await followPanel();
  expect(told()).toEqual([["/api/display/special", {}]]);
  expect(readSentence()).toBe("Showing the planets.");
});

test("the page stops speaking of a surprise soon after it is over", async () => {
  const { endPiece } = await open({ display: BIRTHDAY });
  endPiece();
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 1_100))));
  expect(readSentence()).toBe("Showing the planets.");
});

test("the page stops speaking of the QR code soon after it is gone", async () => {
  const { endPiece } = await open({ display: { showing: "setup", because: "setup" } });
  endPiece();
  await act(async () => void (await new Promise((resolve) => setTimeout(resolve, 1_100))));
  expect(readSentence()).toBe("Showing the planets.");
});

test("a chosen album without photos leads to adding some", async () => {
  await open({
    display: { because: "no-photos", layout: "photos" },
    settings: { layout: "photos" },
    albums: [{ id: "1", name: "Summer", in_rotation: true, photo_count: 0, cover_photo_id: null }],
  });
  expect(readSentence()).toBe("Showing the planets, because Summer is empty.");
  await click("Add photos");
  expect(window.location.hash).toBe("#/photos");
});

test("the picture of the music is asked for again with each track", async () => {
  const playing = { title: "Slow Orbit", artist: "Paper Moons", album: "Tides", is_playing: true };
  await open({
    display: { showing: "now-playing", because: "music" },
    spotify: { configured: true, linked: true, account: "Stargazer", error: "", playing },
  });
  expect(findPicture("Music").querySelector("img")!.src).toContain("Slow%20Orbit");
});

test("while the planets take their turn between the photos, the words are about the planets", async () => {
  await open({
    display: { showing: "photos", layout: "photos", between: "planets", photo: { id: "a", album_id: "1", album_name: "Summer" } },
    settings: { layout: "photos" },
    albums: [{ id: "1", name: "Summer", in_rotation: true, photo_count: 2, cover_photo_id: "a" }],
  });
  expect(readSentence()).toBe("Showing the planets between photos.");
  expect(document.querySelector('[role="img"]')!.getAttribute("aria-label")).toContain("the planets");
  // The photos are still what was chosen, and what the buttons steer
  expect(findPicture("Photos").getAttribute("aria-pressed")).toBe("true");
  expect(document.querySelector('[aria-label="Next photo"]')).not.toBeNull();
});

test("a step through the photos is followed by the photo that is then on the panel", async () => {
  await open({
    display: { showing: "photos", layout: "photos", paused: true, photo: { id: "a", album_id: "1", album_name: "Summer" } },
    settings: { layout: "photos" },
    albums: [{ id: "1", name: "Summer", in_rotation: true, photo_count: 2, cover_photo_id: "a" }],
  });
  expect(readSentence()).toBe("Paused on a photo from Summer.");
  await click("Next photo");
  await followPanel();
  expect(readSentence()).toBe("Paused on a photo from Winter.");
});

test("a forecast that somebody looks through is said to be that, and the chosen screen stays chosen", async () => {
  await open({ display: { showing: "weather", because: "forecast", layout: "planets" } });
  expect(readSentence()).toBe("Showing the forecast that somebody is looking through. It goes away by itself.");
  expect(findPicture("Planets").getAttribute("aria-pressed")).toBe("true");
  expect(findPicture("Weather").getAttribute("aria-pressed")).toBe("false");
});

test("the Moon has the brightness that the schedule asks for, and one set by hand at once", async () => {
  const { told } = await open({ display: { because: "schedule", brightness: 20 } });
  const moon = () => document.querySelector<HTMLInputElement>('input[type="range"]')!;
  expect(moon().value).toBe("20");
  await type("Brightness", "60");
  await act(async () => void moon().dispatchEvent(new KeyboardEvent("keyup", { key: "ArrowRight", bubbles: true })));
  expect(moon().value).toBe("60");
  await followPanel();
  // The settings had it already: it is asked for again to stand over the schedule
  expect(told()).toEqual([["/api/settings", { brightness: 60 }]]);
  expect(moon().value).toBe("60");
});

test("the forest is one of six screens, and leads to its background and its clock", async () => {
  const { told } = await open({});
  const screens = document.querySelectorAll('[aria-label="What the display shows"] button');
  expect([...screens].map(({ textContent }) => textContent)).toEqual(["Planets", "Weather", "Forest", "Garden", "Photos", "Music"]);
  await click("Forest");
  await followPanel();
  expect(told()).toEqual([["/api/display", { layout: "forest" }]]);
  expect(readSentence()).toBe("Showing the forest.");
  expect([...document.querySelectorAll("button")].some(({ textContent }) => textContent === "Forest and clock")).toBe(true);
});

test("the garden leads to the books that it grows from", async () => {
  const { told } = await open({});
  await click("Garden");
  await followPanel();
  expect(told()).toEqual([["/api/display", { layout: "garden" }]]);
  expect(readSentence()).toBe("Showing the garden.");
  await click("See your books");
  expect(window.location.hash).toBe("#/books");
});
