import { existsSync, mkdirSync, readFileSync, rmSync, writeFileSync } from "node:fs";
import { z } from "zod";

// The config has a directory to itself so Docker can mount a volume there and keep it across image updates
const CONFIG_DIRECTORY = "data";
const CONFIG_PATH = `${CONFIG_DIRECTORY}/config.json`;

// A new version reads the config an older version saved, so everything added here needs to be optional or
// have a default
const schema = z.object({
  spotifyRefreshToken: z.string().min(1).optional(),
  settingsPinHash: z.string().min(1).optional(),
  // Saved while a software update installs, so the display knows on its way back up how the update went
  softwareVersionBeforeUpdate: z.string().min(1).optional(),
});

export type Config = z.infer<typeof schema>;

/**
 * Reads the device's saved config, which is empty until setup
 */
export function readConfig(): Config {
  if (!existsSync(CONFIG_PATH)) return {};
  return schema.parse(JSON.parse(readFileSync(CONFIG_PATH, "utf8")));
}

/**
 * Saves changes to the device's config and keeps the rest of it
 */
export function updateConfig(changes: Partial<Config>): void {
  mkdirSync(CONFIG_DIRECTORY, { recursive: true });
  writeFileSync(CONFIG_PATH, JSON.stringify({ ...readConfig(), ...changes }), { mode: 0o600 });
}

/**
 * Forgets everything the device has saved
 */
export function deleteConfig(): void {
  rmSync(CONFIG_PATH, { force: true });
}
