import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { z } from "zod";

// The config has a directory to itself so Docker can mount a volume there and keep it across image updates
const CONFIG_DIRECTORY = "data";
const CONFIG_PATH = `${CONFIG_DIRECTORY}/config.json`;

const schema = z.object({
  spotifyRefreshToken: z.string().min(1).optional(),
});

export type Config = z.infer<typeof schema>;

/**
 * Reads the device's saved config, which is empty until the first login
 */
export function readConfig(): Config {
  if (!existsSync(CONFIG_PATH)) return {};
  return schema.parse(JSON.parse(readFileSync(CONFIG_PATH, "utf8")));
}

/**
 * Saves the device's config, replacing what was there
 */
export function writeConfig(config: Config): void {
  mkdirSync(CONFIG_DIRECTORY, { recursive: true });
  writeFileSync(CONFIG_PATH, JSON.stringify(config), { mode: 0o600 });
}

/**
 * Forgets everything the device has saved, including the Spotify login
 */
export function deleteConfig(): void {
  rmSync(CONFIG_PATH, { force: true });
}
