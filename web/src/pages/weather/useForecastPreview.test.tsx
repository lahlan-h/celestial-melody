import { act, useState } from "react";
import { afterEach, beforeEach, expect, test, vi } from "vitest";

import { StatusProvider } from "../../api/status";
import type { ForecastEntry } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { render } from "../../test/setup";
import { useForecastPreview } from "./useForecastPreview";

const TEN = { hour: "2026-12-22T10:00:00+09:00" };
const ELEVEN = { hour: "2026-12-22T11:00:00+09:00" };
const NOON = { hour: "2026-12-22T12:00:00+09:00" };
const TOMORROW = { day: "2026-12-23" };
/** What the end of a preview is told as below. */
const END = "end";

/** What the display was told, oldest first, and what else a request that has to outlive the page needs. */
let told: unknown[];
let inits: RequestInit[];
/** Answers the oldest request that waits. Without isHeld there is none, because each is answered at once. */
let waiting: ((answer: Response | "unreachable") => void)[];
let isHeld: boolean;
let status: number | "unreachable";
let statusRequests: number;
let isHidden: boolean;

const answerNext = (answer: Response | "unreachable" = new Response("{}")) =>
  act(async () => {
    waiting.shift()!(answer);
    await vi.advanceTimersByTimeAsync(0);
  });
const wait = (ms: number) => act(() => vi.advanceTimersByTimeAsync(ms));

const hide = (event = "visibilitychange") =>
  act(async () => {
    isHidden = true;
    if (event === "pagehide") window.dispatchEvent(new Event("pagehide"));
    else document.dispatchEvent(new Event("visibilitychange"));
  });
const show = () =>
  act(async () => {
    isHidden = false;
    document.dispatchEvent(new Event("visibilitychange"));
  });

let look: (entry: ForecastEntry | null) => Promise<void>;
let leavePage: () => Promise<void>;

const Looker = ({ entry }: { entry: ForecastEntry | null }) => {
  // As the page does it, which has each entry from a new report
  useForecastPreview(entry && { ...entry });
  return null;
};

const Page = () => {
  const [entry, setEntry] = useState<ForecastEntry | null>(null);
  const [isOpen, setIsOpen] = useState(true);
  look = (next) => act(async () => setEntry(next));
  leavePage = () => act(async () => setIsOpen(false));
  return isOpen && <Looker entry={entry} />;
};

beforeEach(async () => {
  vi.useFakeTimers();
  clearResources();
  told = [];
  inits = [];
  waiting = [];
  isHeld = false;
  isHidden = false;
  status = 200;
  statusRequests = 0;
  vi.spyOn(document, "hidden", "get").mockImplementation(() => isHidden);
  vi.stubGlobal("fetch", async (path: string, init: RequestInit) => {
    if (path === "/api/status") {
      statusRequests++;
      return new Response("{}");
    }
    if (path !== "/api/display/forecast-preview") throw new Error(`nobody should ask for ${path}`);
    told.push(init.method === "PUT" ? JSON.parse(init.body as string) : init.method === "DELETE" ? END : init.method);
    inits.push(init);
    const answer = isHeld
      ? await new Promise<Response | "unreachable">((resolve) => waiting.push(resolve))
      : status === "unreachable" ? status : new Response(status === 200 ? "{}" : '{"error":"nothing ahead"}', { status });
    if (answer === "unreachable") throw new TypeError("Failed to fetch");
    return answer;
  });
  await render(
    <StatusProvider>
      <Page />
    </StatusProvider>,
  );
  await wait(0);
});

afterEach(() => vi.restoreAllMocks());

test("the first look ahead asks for that hour, once, with what every change needs", async () => {
  expect(told).toEqual([]);
  await look(TEN);
  await wait(0);
  expect(told).toEqual([TEN]);
  expect(inits[0]).toMatchObject({ method: "PUT", headers: { "X-Celestial": "1", "Content-Type": "application/json" } });
});

test("the same entry of a newer report is not asked for again", async () => {
  await look(TEN);
  await look({ ...TEN });
  expect(told).toEqual([TEN]);
});

test("one request is under way at a time, and then only the latest entry is asked for", async () => {
  isHeld = true;
  await look(TEN);
  await look(ELEVEN);
  await look(NOON);
  await look(TOMORROW);
  expect(told).toEqual([TEN]);
  await answerNext();
  expect(told).toEqual([TEN, TOMORROW]);
  await answerNext();
  expect(told).toEqual([TEN, TOMORROW]);
  expect(waiting).toEqual([]);
});

test("coming back to the entry that is being asked for asks for nothing more", async () => {
  isHeld = true;
  await look(TEN);
  await look(ELEVEN);
  await look(TEN);
  await answerNext();
  expect(told).toEqual([TEN]);
});

test("an entry that stays looked at is asked for again every eight seconds", async () => {
  await look(TEN);
  await wait(7_999);
  expect(told).toEqual([TEN]);
  await wait(1);
  expect(told).toEqual([TEN, TEN]);
  await wait(8_000);
  expect(told).toEqual([TEN, TEN, TEN]);
});

test("an entry that nobody has touched for two minutes is given up, until another is looked at", async () => {
  await look(TEN);
  await wait(15 * 8_000);
  expect(told).toEqual(Array(16).fill(TEN));
  await wait(8_000);
  expect(told).toEqual([...Array(16).fill(TEN), END]);
  await wait(60_000);
  expect(told).toHaveLength(17);

  await look(ELEVEN);
  await wait(8_000);
  expect(told.slice(17)).toEqual([ELEVEN, ELEVEN]);
});

test("moving on starts the two minutes anew", async () => {
  await look(TEN);
  await wait(14 * 8_000);
  await look(ELEVEN);
  await wait(15 * 8_000);
  expect(told.at(-1)).toEqual(ELEVEN);
  await wait(8_000);
  expect(told.at(-1)).toEqual(END);
});

test("moving on starts the eight seconds anew, for the new entry only", async () => {
  await look(TEN);
  await wait(5_000);
  await look(ELEVEN);
  await wait(7_999);
  expect(told).toEqual([TEN, ELEVEN]);
  await wait(1);
  expect(told).toEqual([TEN, ELEVEN, ELEVEN]);
});

test("looking at nothing any more ends the preview, once and for good", async () => {
  await look(TEN);
  await look(null);
  await wait(60_000);
  expect(told).toEqual([TEN, END]);
  expect(inits[1]).toMatchObject({
    method: "DELETE",
    keepalive: true,
    headers: { "X-Celestial": "1", "Content-Type": "application/json" },
  });
});

test("the end waits for the request that is under way, so that it does not come before it", async () => {
  isHeld = true;
  await look(TEN);
  await look(null);
  expect(told).toEqual([TEN]);
  await answerNext();
  expect(told).toEqual([TEN, END]);
});

test("leaving the page ends the preview, and the status is read again for the next one", async () => {
  await look(TEN);
  const before = statusRequests;
  await leavePage();
  expect(told).toEqual([TEN, END]);
  expect(inits[1]!.keepalive).toBe(true);
  await wait(400);
  expect(statusRequests).toBe(before + 1);
  await wait(60_000);
  expect(told).toEqual([TEN, END]);
});

test.each(["visibilitychange", "pagehide"])("a page that is hidden (%s) ends the preview and repeats nothing", async (event) => {
  await look(TEN);
  await hide(event);
  expect(told).toEqual([TEN, END]);
  expect(inits[1]!.keepalive).toBe(true);
  await wait(60_000);
  expect(told).toEqual([TEN, END]);
});

test("a page that closes, which is told so twice, ends the preview once", async () => {
  await look(TEN);
  await hide("visibilitychange");
  await hide("pagehide");
  expect(told).toEqual([TEN, END]);
});

test("a page that is hidden ends the preview without waiting for the request that is under way", async () => {
  isHeld = true;
  await look(TEN);
  await hide();
  expect(told).toEqual([TEN, END]);
  await answerNext();
  await answerNext();
  expect(told).toEqual([TEN, END]);
});

test("a page that comes back with an entry still looked at previews it again, and goes on", async () => {
  await look(TEN);
  await hide();
  await show();
  expect(told).toEqual([TEN, END, TEN]);
  await wait(8_000);
  expect(told).toEqual([TEN, END, TEN, TEN]);
});

test("a page that comes back before its request was answered previews the entry again too", async () => {
  isHeld = true;
  await look(TEN);
  await hide();
  await show();
  await answerNext();
  expect(told).toEqual([TEN, END, TEN]);
});

test("without a preview nothing is sent when the page is hidden, shown or left", async () => {
  await hide();
  await hide("pagehide");
  await show();
  await leavePage();
  await wait(60_000);
  expect(told).toEqual([]);
});

test("nothing is sent for an ended preview when the page is hidden or left", async () => {
  await look(TEN);
  await look(null);
  await hide();
  await leavePage();
  expect(told).toEqual([TEN, END]);
});

test.each([409, 500, "unreachable"] as const)("a failure (%s) stays quiet and does not stop what follows", async (failure) => {
  status = failure;
  await look(TEN);
  await wait(0);
  expect(document.body.textContent).toBe("");
  status = 200;
  await look(ELEVEN);
  expect(told).toEqual([TEN, ELEVEN]);
  await wait(8_000);
  expect(told).toEqual([TEN, ELEVEN, ELEVEN]);
  await look(null);
  expect(told).toEqual([TEN, ELEVEN, ELEVEN, END]);
});

test("an entry that is still looked at after a lost request is asked for again with the next repeat", async () => {
  status = "unreachable";
  await look(TEN);
  status = 200;
  await wait(8_000);
  expect(told).toEqual([TEN, TEN]);
});
