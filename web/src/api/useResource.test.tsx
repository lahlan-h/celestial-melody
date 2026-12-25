import { act } from "react";
import { beforeEach, expect, test, vi } from "vitest";

import { fakeDisplay, render, settle } from "../test/setup";
import { clearResources, setResource, useResource, type Resource } from "./useResource";

let resource: Resource<{ count: number }>;

const Reader = () => {
  resource = useResource<{ count: number }>("/api/thing");
  return null;
};

beforeEach(() => clearResources());

test("a resource goes from loading to loaded, and keeps its data when a refresh fails", async () => {
  let isBroken = false;
  fakeDisplay(() => (isBroken ? { status: 502, body: { error: "It failed." } } : { body: { count: 1 } }));
  await render(<Reader />);
  await settle();
  expect(resource).toMatchObject({ data: { count: 1 }, error: null, isRefreshing: false });

  isBroken = true;
  await act(() => resource.refresh());
  expect(resource.data).toEqual({ count: 1 });
  expect(resource.error?.message).toBe("It failed.");
});

test("a resource that never loaded has an error and no data", async () => {
  fakeDisplay(() => ({ status: 502, body: { error: "It failed." } }));
  await render(<Reader />);
  await settle();
  expect(resource.data).toBeUndefined();
  expect(resource.error?.message).toBe("It failed.");
});

test("a change shows at once and can be taken back", async () => {
  fakeDisplay(() => ({ body: { count: 1 } }));
  await render(<Reader />);
  await settle();

  let undo = () => {};
  await act(async () => void (undo = resource.change(({ count }) => ({ count: count + 1 }))));
  expect(resource.data).toEqual({ count: 2 });
  await act(async () => undo());
  expect(resource.data).toEqual({ count: 1 });
});

test("an answer that was asked for before a change does not undo it", async () => {
  fakeDisplay(() => ({ body: { count: 1 } }));
  await render(<Reader />);
  await settle();
  await act(async () => {
    const refresh = resource.refresh();
    setResource("/api/thing", { count: 7 });
    await refresh;
  });
  expect(resource.data).toEqual({ count: 7 });
});

test("what the display says is gone is not shown any longer", async () => {
  let isGone = false;
  fakeDisplay(() => (isGone ? { status: 404, body: { error: "No such thing." } } : { body: { count: 1 } }));
  await render(<Reader />);
  await settle();
  isGone = true;
  await act(() => resource.refresh());
  expect(resource).toMatchObject({ data: undefined, error: { status: 404 } });
});

test.each([
  ["last", [0, 1]],
  ["first", [1, 0]],
])("of two answers under way the one asked for later stays, when it arrives %s", async (_, order) => {
  let poll: Resource<{ count: number }>;
  const Poll = () => {
    poll = useResource<{ count: number }>("/api/thing");
    return null;
  };
  fakeDisplay(() => ({ body: { count: 1 } }));
  await render(
    <>
      <Poll />
      <Reader />
    </>,
  );
  await settle();

  const answers: Array<() => void> = [];
  let count = 1;
  vi.stubGlobal("fetch", () => {
    const body = JSON.stringify({ count: ++count });
    return new Promise<Response>((resolve) => answers.push(() => resolve(new Response(body))));
  });
  await act(async () => {
    const requests = [poll.refresh(), resource.refresh()];
    for (const index of order) {
      answers[index]!();
      await requests[index];
    }
  });
  expect(resource.data).toEqual({ count: 3 });
});
