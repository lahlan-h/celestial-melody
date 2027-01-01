// A display to develop the dashboard against: every route of the API, answered from memory.
//
// Each scenario is a display of its own. A page opened as http://localhost:5180/?scenario=locked#/ gets that
// one for all of its requests, since each names the page that made it in its Referer header.
import { createServer, type IncomingMessage, type ServerResponse } from "node:http";

import { booksRoutes } from "../src/pages/books/mock.ts";
import { photosRoutes } from "../src/pages/photos/mock.ts";
import { weatherRoutes } from "../src/pages/weather/mock.ts";
import { accessRoutes, isLocked, OPEN_PATHS } from "./access.ts";
import { artRoutes, drawFrame } from "./frames.ts";
import { matchPath, Refusal, type MockAnswer } from "./http.ts";
import { DEFAULT_SCENARIO, SCENARIOS } from "./scenarios.ts";
import { isRestarting, settingsRoutes } from "./settings.ts";
import { statusRoutes } from "./status.ts";
import { createWorld, type World } from "./world.ts";

const PORT = Number(process.env.PORT ?? 5190);
const FRAME_MS = 1000 / 15;
const MAX_BODY_BYTES = 8 * 1024 * 1024;
/** The questions that send the display to the internet, which only the dashboard may ask. */
const SEARCHES = ["/api/books/search", "/api/weather/places"];

const ROUTES = [
  ...accessRoutes, ...statusRoutes, ...booksRoutes, ...photosRoutes, ...weatherRoutes, ...settingsRoutes, ...artRoutes,
];
const worlds = new Map<string, World>();

const findWorld = (name: string): World => {
  const scenario = SCENARIOS[name];
  if (!scenario) throw new Refusal(404, `There is no scenario named ${name}. GET /mock lists them.`);
  let world = worlds.get(name);
  if (!world) worlds.set(name, (world = createWorld(scenario)));
  return world;
};

const readScenarioName = (request: IncomingMessage, address: URL): string => {
  const page = request.headers.referer;
  return (
    address.searchParams.get("scenario") ??
    (page ? new URL(page).searchParams.get("scenario") : null) ??
    DEFAULT_SCENARIO
  );
};

const readBody = async (request: IncomingMessage): Promise<Buffer> => {
  const parts: Buffer[] = [];
  let size = 0;
  for await (const part of request) {
    size += part.length;
    if (size > MAX_BODY_BYTES) throw new Refusal(413, "That is too large.");
    parts.push(part);
  }
  return Buffer.concat(parts);
};

const parseBody = (bytes: Buffer): Record<string, unknown> => {
  try {
    return JSON.parse(bytes.toString()) as Record<string, unknown>;
  } catch {
    throw new Refusal(400, "The request is not the expected JSON.");
  }
};

const reply = (response: ServerResponse, { status, headers, body }: MockAnswer) => {
  const isRaw = Buffer.isBuffer(body) || typeof body === "string";
  response.writeHead(status, { "Content-Type": "application/json", "Cache-Control": "no-store", ...headers });
  response.end(isRaw ? body : JSON.stringify(body));
};

const streamPreview = (world: World, response: ServerResponse) => {
  response.writeHead(200, { "Content-Type": "text/event-stream", "Cache-Control": "no-store" });
  let sent = "";
  const timer = setInterval(() => {
    if (isRestarting(world)) return response.destroy();
    const frame = drawFrame(world);
    // As the app does it, a picture that has not changed is not sent again
    if (frame !== sent) response.write(`event: frame\ndata: ${frame}\n\n`);
    sent = frame;
  }, FRAME_MS);
  response.on("close", () => clearInterval(timer));
};

const answerRequest = async (request: IncomingMessage, response: ServerResponse) => {
  const address = new URL(request.url ?? "/", "http://mock");
  const method = request.method ?? "GET";

  if (address.pathname === "/mock") {
    const list = Object.entries(SCENARIOS).map(([name, { description }]) => [name, description]);
    return reply(response, { status: 200, body: Object.fromEntries(list) });
  }
  if (address.pathname === "/mock/reset" && method === "POST") {
    worlds.clear();
    return reply(response, { status: 200, body: {} });
  }

  const world = findWorld(readScenarioName(request, address));
  const bytes = await readBody(request);
  const { scenario } = world;
  if (scenario.isUnreachable || isRestarting(world)) return request.socket.destroy();
  if (scenario.latencyMs) await new Promise((resolve) => setTimeout(resolve, scenario.latencyMs));

  const cookie = request.headers.cookie ?? "";
  if (isLocked(world, cookie) && !OPEN_PATHS.includes(address.pathname)) throw new Refusal(401, "locked");
  if (address.pathname === "/api/preview") return streamPreview(world, response);

  const isChange = method !== "GET";
  // The searches are the questions that send the display to the internet
  const isGuarded = isChange || SEARCHES.includes(address.pathname);
  if (isGuarded && request.headers["x-celestial"] !== "1") throw new Refusal(403, "missing X-Celestial header");
  if (isChange && scenario.refusal) throw new Refusal(500, scenario.refusal);

  for (const route of ROUTES) {
    const params = route.method === method ? matchPath(route.path, address.pathname) : null;
    if (!params) continue;
    const contentType = request.headers["content-type"] ?? "";
    const body = isChange && contentType === "application/json" ? parseBody(bytes) : {};
    return reply(
      response,
      route.answer({ world, params, query: address.searchParams, body, bytes, contentType, cookie }),
    );
  }
  throw new Refusal(404, `There is no ${method} ${address.pathname}.`);
};

const server = createServer((request, response) => {
  answerRequest(request, response).catch((error: unknown) => {
    if (error instanceof Refusal) {
      return reply(response, { status: error.status, body: { error: error.message, ...error.extra } });
    }
    console.error(request.method, request.url, error);
    reply(response, { status: 500, body: { error: "The mock failed; see its terminal." } });
  });
});

server.listen(PORT, () => {
  console.log(`A simulated display on http://localhost:${PORT}. Open the dashboard with ?scenario=<name>:`);
  for (const [name, { description }] of Object.entries(SCENARIOS)) console.log(`  ${name.padEnd(14)}${description}`);
});
