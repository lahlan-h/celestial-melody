import type { Condition, Place, Weather } from "../../api/types.ts";
import { image, json, Refusal, type Route } from "../../../mock/http.ts";
import { toSeeThroughPNG, type Color, type Painting } from "../../../mock/picture.ts";
import type { Scenario } from "../../../mock/scenarios.ts";
import type { World } from "../../../mock/world.ts";

const MINUTE_MS = 60_000;
const HOUR_MS = 60 * MINUTE_MS;
const DAY_MS = 24 * HOUR_MS;

export const MELBOURNE: Place = {
  name: "Melbourne",
  region: "Victoria",
  country: "Australia",
  latitude: -37.81,
  longitude: 144.96,
  timezone: "Australia/Melbourne",
};

const PLACES: readonly Place[] = [
  MELBOURNE,
  { name: "Melbourne", region: "Florida", country: "United States", latitude: 28.08, longitude: -80.61, timezone: "America/New_York" },
  { name: "Melbourne", region: "Arkansas", country: "United States", latitude: 36.06, longitude: -91.91, timezone: "America/Chicago" },
  { name: "Hobart", region: "Tasmania", country: "Australia", latitude: -42.88, longitude: 147.33, timezone: "Australia/Hobart" },
  { name: "London", region: "England", country: "United Kingdom", latitude: 51.51, longitude: -0.13, timezone: "Europe/London" },
];

const DESCRIPTIONS: Record<Condition, string> = {
  clear: "Clear",
  "partly-cloudy": "Partly cloudy",
  cloudy: "Cloudy",
  fog: "Fog",
  drizzle: "Drizzle",
  rain: "Rain",
  "heavy-rain": "Heavy rain",
  sleet: "Sleet",
  snow: "Snow",
  thunderstorm: "Thunderstorm",
};

export interface WeatherWorld {
  condition: Condition;
  /** How old the forecast is. */
  ageMs: number;
  isEmpty: boolean;
  /** When a place was chosen whose forecast is still on its way, or 0. */
  awaitedUntil: number;
  /** The panel previews an entry of the forecast until then. */
  previewedUntil: number;
}

export const createWeather = (scenario: Scenario): WeatherWorld => ({
  condition: "partly-cloudy",
  ageMs: scenario.isOffline ? 3 * HOUR_MS : 7 * MINUTE_MS,
  isEmpty: scenario.isEmpty ?? false,
  awaitedUntil: 0,
  previewedUntil: 0,
});

/** Melbourne's summer offset stands in for every place's: only the hours' shape matters here. */
const at = (time: number) => `${new Date(time + 11 * HOUR_MS).toISOString().slice(0, 19)}+11:00`;

const HOURS: readonly Condition[] = ["partly-cloudy", "partly-cloudy", "cloudy", "drizzle", "rain", "cloudy", "clear", "clear"];
const DAYS: readonly Condition[] = ["partly-cloudy", "rain", "thunderstorm", "cloudy", "clear", "clear", "partly-cloudy"];

const forecast = (world: World): Weather => {
  const { place, units } = world.settings.settings.weather;
  const isFahrenheit = units === "fahrenheit";
  const degrees = (celsius: number) => Math.round((isFahrenheit ? celsius * 1.8 + 32 : celsius) * 10) / 10;
  const base = {
    place,
    units,
    wind_unit: isFahrenheit ? "mph" : "km/h",
  };
  if (place === null || world.weather.isEmpty || Date.now() < world.weather.awaitedUntil) {
    return { ...base, fetched_at: null, stale: false, error: "", current: null, hourly: [], daily: [] };
  }

  if (!world.settings.dev.clock_synced) {
    // It started without the internet, and cannot tell how old the forecast on its card is
    const error = "Couldn't reach the weather service.";
    return { ...base, fetched_at: at(Date.now() - 2 * DAY_MS), stale: true, error, current: null, hourly: [], daily: [] };
  }

  const now = Date.now();
  const thisHour = Math.floor(now / HOUR_MS) * HOUR_MS;
  const today = Math.floor((now + 11 * HOUR_MS) / DAY_MS) * DAY_MS - 11 * HOUR_MS;
  return {
    ...base,
    fetched_at: at(now - world.weather.ageMs),
    stale: world.weather.ageMs > 90 * MINUTE_MS,
    error: world.settings.dev.offline ? "Couldn't reach the weather service." : "",
    current: {
      condition: world.weather.condition,
      is_day: true,
      description: DESCRIPTIONS[world.weather.condition],
      temperature: degrees(21.4),
      feels_like: degrees(20.1),
      humidity: 55,
      wind_speed: isFahrenheit ? 7 : 12,
    },
    hourly: Array.from({ length: 25 }, (_, index) => {
      const time = thisHour + index * HOUR_MS;
      const hour = new Date(time + 11 * HOUR_MS).getUTCHours();
      const condition = HOURS[Math.floor(index / 3)]!;
      return {
        time: at(time),
        condition,
        is_day: hour >= 6 && hour < 21,
        temperature: degrees(18 + 6 * Math.sin(((hour - 9) / 24) * 2 * Math.PI)),
        precipitation_chance: { drizzle: 45, rain: 80, cloudy: 20 }[condition as string] ?? 5,
      };
    }),
    daily: DAYS.map((condition, index) => ({
      date: at(today + index * DAY_MS).slice(0, 10),
      condition,
      high: degrees(24 + ((index * 5) % 7)),
      low: degrees(13 + ((index * 3) % 5)),
      precipitation_chance: condition === "rain" || condition === "thunderstorm" ? 85 : 10,
      sunrise: at(today + index * DAY_MS + 5 * HOUR_MS + 54 * MINUTE_MS),
      sunset: at(today + index * DAY_MS + 20 * HOUR_MS + 42 * MINUTE_MS),
    })),
  };
};

const PREVIEW_LASTS_MS = 20_000;

const previewForecast = (world: World, { hour, day }: Record<string, unknown>) => {
  if ((typeof hour === "string") === (typeof day === "string")) {
    throw new Refusal(400, "The body must name an hour or a day of the forecast.");
  }
  const { hourly, daily } = forecast(world);
  // The first of each is the present one
  const isAhead = hourly.slice(1).some(({ time }) => time === hour) || daily.slice(1).some(({ date }) => date === day);
  if (!isAhead) throw new Refusal(409, "The forecast has nothing ahead for that time.");
  world.weather.previewedUntil = Date.now() + PREVIEW_LASTS_MS;
  return {};
};

// The panel's own signs, as internal/scene/signs.go has them
const INKS: Record<string, Color> = {
  y: [255, 176, 56],
  w: [176, 196, 212],
  g: [78, 96, 118],
  b: [48, 132, 255],
  s: [230, 240, 255],
  p: [128, 172, 204],
};
const SIGN_SIZE = 9;
const SIGNS: Record<Condition | "clear-night" | "partly-cloudy-night", string> = {
  clear: "....y.... .y.....y. ...yyy... ..yyyyy.. y.yyyyy.y ..yyyyy.. ...yyy... .y.....y. ....y....",
  "partly-cloudy": "......y.. ..y.....y .....yy.. ....yyyy. ..www.yy. .wwwww.y. wwwwwwww. wwwwwwww. .gggggg..",
  cloudy: ".....gg.. ....gggg. ..ww.gggg .wwww.ggg wwwwww.g. wwwwwwww. wwwwwwww. .gggggg.. .........",
  fog: "..wwwww.. ......... wwwwwww.. ......... ..wwwwwww ......... wwwwwww.. ......... ..wwwww..",
  drizzle: "...ww.... .wwwwww.. wwwwwwwww .ggggggg. ......... ..b...b.. ......... ....b.... .........",
  rain: "...ww.... .wwwwww.. wwwwwwwww .ggggggg. ......... ..b..b..b .b..b..b. ......... ...b..b..",
  "heavy-rain": "...gg.... .gggggg.. ggggggggg .ggggggg. ..b.b.b.b .b.b.b.b. b.b.b.b.. ...b.b.b. ..b.b.b..",
  sleet: "...ww.... .wwwwww.. wwwwwwwww .ggggggg. ......... .s..b..s. sss.b.sss .s.....s. ....b....",
  snow: "....s.... .s..s..s. ..s.s.s.. ...sss... sssssssss ...sss... ..s.s.s.. .s..s..s. ....s....",
  thunderstorm: "...gg.... .gggggg.. ggggggggg .ggggggg. ....yy... ...yy.... ..yyyy... ....y.... ...y.....",
  "clear-night": "...s..... ...s..... ..sss.... sssssss.. ..sss.... ...s...p. ...s..ppp .......p. .........",
  "partly-cloudy-night": "......s.. ......s.. ....sssss ......s.. ..ww..s.. .wwww.... wwwwwww.. wwwwwwww. .gggggg..",
};

const paintSign = (condition: Condition, isDay: boolean): Painting => {
  const night = `${condition}-night`;
  const rows = SIGNS[!isDay && night in SIGNS ? (night as "clear-night") : condition].split(" ");
  return (x, y) => INKS[rows[Math.floor(y * SIGN_SIZE)]![Math.floor(x * SIGN_SIZE)]!] ?? [0, 0, 0];
};

export const weatherRoutes: Route[] = [
  json("GET", "/api/weather", ({ world }) => forecast(world)),
  json("GET", "/api/weather/places", ({ world, query }) => {
    if (world.settings.dev.offline) throw new Refusal(502, "Couldn't reach the weather service.");
    if (world.weather.isEmpty) return [];
    const wanted = (query.get("q") ?? "").trim().toLowerCase();
    return PLACES.filter((place) => wanted !== "" && place.name.toLowerCase().startsWith(wanted));
  }),
  json("PUT", "/api/display/forecast-preview", ({ world, body }) => previewForecast(world, body)),
  json("DELETE", "/api/display/forecast-preview", ({ world }) => {
    world.weather.previewedUntil = 0;
    return {};
  }),
  image("/api/art/weather/:name.png", ({ params }) => {
    const [, condition, time] = /^(.*)-(day|night)$/.exec(params.name!) ?? [];
    if (condition === undefined || !(condition in DESCRIPTIONS)) throw new Refusal(404, "There is no such picture.");
    return { type: "image/png", bytes: toSeeThroughPNG(paintSign(condition as Condition, time === "day"), SIGN_SIZE, SIGN_SIZE) };
  }),
];
