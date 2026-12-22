import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { ApiError } from "../../api/client";
import type { Place } from "../../api/types";
import { clearResources } from "../../api/useResource";
import { fakeDisplay, render, settle, submit, type } from "../../test/setup";
import PlaceSearch from "./PlaceSearch";

const HOBART: Place = {
  name: "Hobart", region: "Tasmania", country: "Australia", latitude: -42.9, longitude: 147.3, timezone: "Australia/Hobart",
};

const FOUND: Record<string, Place[]> = {
  Hobart: [HOBART],
  Springfield: Array.from({ length: 8 }, (_, index) => ({ ...HOBART, name: "Springfield", latitude: index })),
};
const HINT = "put a comma before its state";

const search = async (name: string, choose: (place: Place) => Promise<void> = async () => {}) => {
  const requests = fakeDisplay(({ path }) => ({ body: FOUND[path.split("q=")[1]!] ?? [] }));
  await render(<PlaceSearch label="Place" autoFocus={false} choose={choose} />);
  await type("Place", name);
  await submit();
  await settle();
  return requests;
};

beforeEach(() => clearResources());

test("one letter is not searched for", async () => {
  expect(await search("H")).toEqual([]);
});

test("a name nobody has heard of is said to be one", async () => {
  await search("Xq");
  expect(document.body.textContent).toContain("No place found with that name.");
  expect(document.body.textContent).toContain(HINT);
});

test("a full list of places of one name says how to find another", async () => {
  await search("Springfield");
  expect(document.body.textContent).toContain(HINT);
});

test("a short list says nothing more", async () => {
  await search("Hobart");
  expect(document.body.textContent).not.toContain(HINT);
});

test("a place that is refused says why, and what was found stays", async () => {
  const choose = vi.fn(async () => {
    throw new ApiError("The display couldn't save that.", 500);
  });
  await search("Hobart", choose);
  const row = document.querySelector<HTMLElement>("button")!;
  expect(row.textContent).toBe("HobartTasmania, Australia");
  await act(async () => row.click());
  expect(choose).toHaveBeenCalledWith(HOBART);
  expect(document.querySelector("[role=alert]")!.textContent).toBe("The display couldn't save that.");
  expect(document.body.textContent).toContain("Tasmania, Australia");
});
