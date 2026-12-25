import { expect, test, vi } from "vitest";

import { fakeDisplay } from "../test/setup";
import { ApiError, get, onTrouble, savingStore, send } from "./client";

const failureOf = async (request: Promise<unknown>): Promise<ApiError> => {
  try {
    await request;
  } catch (error) {
    if (error instanceof ApiError) return error;
    throw error;
  }
  throw new Error("the request did not fail");
};

test("every change carries the display's own header, and a question does not", async () => {
  const requests = fakeDisplay(() => ({}));
  await get("/api/albums");
  await send("DELETE", "/api/albums/1");
  await send("POST", "/api/albums/1/photos", new Blob(["photo"], { type: "image/jpeg" }));

  expect(requests[0]!.headers).not.toHaveProperty("X-Celestial");
  expect(requests[1]!.headers).toEqual({ "X-Celestial": "1", "Content-Type": "application/json" });
  expect(requests[2]!.headers).toEqual({ "X-Celestial": "1", "Content-Type": "image/jpeg" });
});

test.each([
  [400, { error: "An album's name has 1 to 40 characters." }, "An album's name has 1 to 40 characters."],
  [409, { error: "the updater is busy" }, "The updater is busy."],
  [401, { error: "locked" }, "The display is locked. Enter your PIN again."],
  [500, {}, "The display couldn't do that (500). Try again."],
])("a %i with %j reads %j", async (status, body, sentence) => {
  fakeDisplay(() => ({ status, body }));
  const error = await failureOf(send("POST", "/api/anything"));
  expect(error.message).toBe(sentence);
  expect(error.status).toBe(status);
});

test("being told to wait carries for how long", async () => {
  fakeDisplay(() => ({ status: 429, body: { error: "Too many wrong PINs.", retry_after_seconds: 42 } }));
  expect((await failureOf(send("POST", "/api/unlock"))).retryAfterSeconds).toBe(42);
});

test("no answer is one kind of failure, and the gates hear of it", async () => {
  const heard = vi.fn();
  const stop = onTrouble(heard);
  fakeDisplay(() => "unreachable");
  expect((await failureOf(get("/api/status"))).isUnreachable).toBe(true);
  expect(heard).toHaveBeenCalledExactlyOnceWith("unreachable");
  stop();
});

test("a locked display is told to the gates, but a wrong PIN is not", async () => {
  const heard = vi.fn();
  const stop = onTrouble(heard);
  fakeDisplay(({ path }) =>
    path !== "/api/status"
      ? { status: 401, body: { error: "That PIN isn't right. Try again." } }
      : { status: 401, body: { error: "locked" } },
  );
  expect((await failureOf(send("POST", "/api/unlock"))).message).toBe("That PIN isn't right. Try again.");
  await failureOf(send("PUT", "/api/pin", { current: "0000", new: "1234" }));
  expect(heard).not.toHaveBeenCalled();
  await failureOf(get("/api/status"));
  expect(heard).toHaveBeenCalledExactlyOnceWith("locked");
  stop();
});

test("the header says a change is being saved until the last one is", async () => {
  fakeDisplay(({ path }) => (path === "/refused" ? { status: 400 } : {}));
  const both = Promise.all([send("POST", "/one"), send("POST", "/two")]);
  expect(savingStore.read()).toBe("saving");
  await both;
  expect(savingStore.read()).toBe("saved");

  await failureOf(send("POST", "/refused"));
  expect(savingStore.read()).toBe("idle");
});
