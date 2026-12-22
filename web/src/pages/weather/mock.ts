import type { Condition, Place, Weather } from "../../api/types.ts";
import { image, json, Refusal, type Route } from "../../../mock/http.ts";
import { toPNG, type Color, type Painting } from "../../../mock/picture.ts";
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
}

export const createWeather = (scenario: Scenario): WeatherWorld => ({
  condition: "partly-cloudy",
  ageMs: scenario.isOffline ? 3 * HOUR_MS : 7 * MINUTE_MS,
  isEmpty: scenario.isEmpty ?? false,
  awaitedUntil: 0,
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
    temperature_unit: isFahrenheit ? "°F" : "°C",
    wind_unit: isFahrenheit ? "mph" : "km/h",
  };
  if (place === null || world.weather.isEmpty || Date.now() < world.weather.awaitedUntil) {
    return { ...base, fetched_at: null, stale: false, error: "", current: null, hourly: [], daily: [] };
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
      wind_direction: 270,
    },
    hourly: Array.from({ length: 24 }, (_, index) => {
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

// As internal/scene draws them
const ICON_SIZE = 22;

const DROPS: Partial<Record<Condition, { color: Color; every: number }>> = {
  drizzle: { color: [120, 170, 220], every: 6 },
  rain: { color: [80, 150, 230], every: 4 },
  "heavy-rain": { color: [60, 130, 240], every: 3 },
  sleet: { color: [170, 200, 230], every: 4 },
  snow: { color: [240, 245, 255], every: 5 },
  thunderstorm: { color: [80, 130, 220], every: 5 },
};

/** Stands in for the panel's own pixel art, which only the app has. */
const paintIcon = (condition: Condition, isDay: boolean): Painting => (x, y) => {
  const column = Math.floor(x * ICON_SIZE);
  const row = Math.floor(y * ICON_SIZE);
  const isNear = (centreX: number, centreY: number, radius: number) =>
    Math.hypot(column + 0.5 - centreX, row + 0.5 - centreY) < radius;
  const drops = DROPS[condition];

  if (condition === "fog") return row % 4 === 1 && row > 5 && row < 19 ? [150, 160, 172] : [0, 0, 0];
  if (condition === "thunderstorm" && row > 14 && row < 22 && column === 13 - Math.floor((row - 14) / 2)) {
    return [255, 220, 90];
  }
  if (condition !== "clear") {
    const isCloud = isNear(9, 12, 4.5) || isNear(14, 10, 5.5) || (row >= 11 && row < 16 && column > 4 && column < 20);
    if (isCloud) return condition === "partly-cloudy" ? [225, 230, 238] : [150, 160, 176];
    if (drops && row > 16 && (row + column * 2) % drops.every === 0 && column > 5 && column < 19) return drops.color;
  }
  if (condition === "clear" || condition === "partly-cloudy") {
    const centre = condition === "clear" ? 11 : 8;
    if (isDay && isNear(centre, centre, 5)) return [255, 200, 70];
    if (!isDay && isNear(centre, centre, 5) && !isNear(centre + 3, centre - 2, 4.5)) return [220, 226, 240];
  }
  return [0, 0, 0];
};

export const weatherRoutes: Route[] = [
  json("GET", "/api/weather", ({ world }) => forecast(world)),
  json("GET", "/api/weather/places", ({ world, query }) => {
    if (world.settings.dev.offline) throw new Refusal(502, "Couldn't reach the weather service.");
    if (world.weather.isEmpty) return [];
    const wanted = (query.get("q") ?? "").trim().toLowerCase();
    return PLACES.filter((place) => wanted !== "" && place.name.toLowerCase().startsWith(wanted));
  }),
  image("/api/art/weather/:name.png", ({ params }) => {
    const [, condition, time] = /^(.*)-(day|night)$/.exec(params.name!) ?? [];
    if (condition === undefined || !(condition in DESCRIPTIONS)) throw new Refusal(404, "There is no such picture.");
    return { type: "image/png", bytes: toPNG(paintIcon(condition as Condition, time === "day"), ICON_SIZE, ICON_SIZE) };
  }),
  json("GET", "/api/quote", () => ({
    text: "Somewhere, something incredible is waiting to be known.",
    author: "Carl Sagan",
  })),
];
