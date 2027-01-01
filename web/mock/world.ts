import { createBooks, type BooksWorld } from "../src/pages/books/mock.ts";
import { createPhotos, type PhotosWorld } from "../src/pages/photos/mock.ts";
import { createWeather, type WeatherWorld } from "../src/pages/weather/mock.ts";
import { createAccess, type AccessWorld } from "./access.ts";
import type { Scenario } from "./scenarios.ts";
import { createSettings, type SettingsWorld } from "./settings.ts";

/** One simulated display. Each scenario has its own, which keeps the changes made to it until a reset. */
export interface World {
  scenario: Scenario;
  startedAt: number;
  access: AccessWorld;
  books: BooksWorld;
  photos: PhotosWorld;
  weather: WeatherWorld;
  settings: SettingsWorld;
  /** Where the slideshow is. */
  slideshow: { index: number; paused: boolean; shownSince: number };
}

export const createWorld = (scenario: Scenario): World => ({
  scenario,
  startedAt: Date.now(),
  access: createAccess(scenario),
  books: createBooks(scenario),
  photos: createPhotos(scenario),
  weather: createWeather(scenario),
  settings: createSettings(scenario),
  slideshow: { index: 0, paused: false, shownSince: Date.now() },
});
