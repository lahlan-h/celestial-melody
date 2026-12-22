import { get } from "../../api/client";
import type { Weather } from "../../api/types";
import { setResource } from "../../api/useResource";

export const WEATHER_PATH = "/api/weather";

/** Asks again after the place or the units have changed: what the page remembers is of the ones before. */
export const refreshWeather = async () => {
  try {
    setResource(WEATHER_PATH, await get<Weather>(WEATHER_PATH));
  } catch {
    // The page then loads it as if for the first time, and says itself what is wrong
    setResource(WEATHER_PATH, undefined);
  }
};
