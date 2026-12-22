import type { World } from "./world.ts";

export interface MockRequest {
  world: World;
  /** The parts of the address that the route's ":names" stand for. */
  params: Record<string, string>;
  query: URLSearchParams;
  /** The parsed JSON, for a request that carries some. */
  body: Record<string, unknown>;
  /** The bytes as they came, for a photo. */
  bytes: Buffer;
  contentType: string;
  cookie: string;
}

export interface MockAnswer {
  status: number;
  headers?: Record<string, string>;
  body: unknown;
}

export interface Route {
  method: string;
  /** Such as "/api/albums/:id". */
  path: string;
  answer: (request: MockRequest) => MockAnswer;
}

/** An answer that is a refusal, with the sentence the owner reads. Throw it from a route. */
export class Refusal extends Error {
  readonly status: number;
  readonly extra: Record<string, unknown>;

  constructor(status: number, sentence: string, extra: Record<string, unknown> = {}) {
    super(sentence);
    this.status = status;
    this.extra = extra;
  }
}

/** Makes a route that answers with JSON: whatever the function returns. */
export const json = (
  method: string,
  path: string,
  answer: (request: MockRequest) => unknown,
  status = 200,
): Route => ({
  method,
  path,
  answer: (request) => ({ status, body: answer(request) }),
});

/** Makes a route that answers with a picture. */
export const image = (
  path: string,
  answer: (request: MockRequest) => { type: string; bytes: Buffer },
  cacheControl = "no-store",
): Route => ({
  method: "GET",
  path,
  answer: (request) => {
    const { type, bytes } = answer(request);
    return { status: 200, headers: { "Content-Type": type, "Cache-Control": cacheControl }, body: bytes };
  },
});

/** The route's params if the address is one of its own, and otherwise null. */
export const matchPath = (pattern: string, path: string): Record<string, string> | null => {
  // A name can be part of a segment, as in "/api/art/weather/:name.png"
  const names: string[] = [];
  const expression = pattern.replace(/\./g, "\\.").replace(/:(\w+)/g, (_, name: string) => {
    names.push(name);
    return "([^/]+)";
  });
  const found = new RegExp(`^${expression}$`).exec(path);
  return found && Object.fromEntries(names.map((name, index) => [name, decodeURIComponent(found[index + 1]!)]));
};
