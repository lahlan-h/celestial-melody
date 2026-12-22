import type { Option } from "../components/Segmented";
import type { Layout } from "../api/types";

/** The layouts as the dashboard names them, everywhere it names one. */
export const LAYOUT_OPTIONS: readonly Option<Layout>[] = [
  { value: "photos", name: "Photos", detail: "Your albums as a slideshow" },
  { value: "photos-info", name: "Photos and info", detail: "Your albums, with the time and weather" },
  { value: "clock-weather", name: "Clock and weather", detail: "The time and the weather on one screen" },
  { value: "now-playing", name: "Now playing", detail: "The record that's on, from Spotify" },
];

export const LAYOUT_NAMES = Object.fromEntries(
  LAYOUT_OPTIONS.map((option) => [option.value, option.name]),
) as Record<Layout, string>;
