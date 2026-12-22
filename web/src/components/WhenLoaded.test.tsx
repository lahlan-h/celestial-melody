import { expect, test, vi } from "vitest";

import { ApiError } from "../api/client";
import { click, render } from "../test/setup";
import WhenLoaded from "./WhenLoaded";

const show = (resource: { data?: string; error?: ApiError }, refresh = vi.fn()) =>
  render(
    <WhenLoaded
      resource={{ data: resource.data, error: resource.error ?? null, isRefreshing: false, refresh }}
      failure="Your albums couldn't be loaded."
    >
      {(albums) => <p>{albums}</p>}
    </WhenLoaded>,
  );

const FAILURE = new ApiError("The card cannot be read.", 500);
const shown = () => document.body.textContent;

test("what is loading says so", async () => {
  await show({});
  expect(shown()).toBe("Loading…");
});

test("what could not be loaded says why and can be asked for again", async () => {
  const refresh = vi.fn();
  await show({ error: FAILURE }, refresh);
  expect(document.querySelector("h1")!.textContent).toBe("Your albums couldn't be loaded.");
  expect(shown()).toContain("The card cannot be read.");
  await click("Try again");
  expect(refresh).toHaveBeenCalledOnce();
});

test("what is there stays when a later refresh fails", async () => {
  await show({ data: "Summer", error: FAILURE });
  expect(shown()).toBe("Summer");
});
