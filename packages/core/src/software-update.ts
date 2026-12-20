import { z } from "zod";
import rootPackage from "../../../package.json" with { type: "json" };

// Each release is tagged with the root package.json's version (see "Releasing a version" in the README)
export const SOFTWARE_VERSION = rootPackage.version;

// Watchtower runs beside this container and publishes its API on the Pi's own address (see compose.yaml)
const WATCHTOWER_URL = "http://127.0.0.1:8080";
// Matches the token in compose.yaml
const WATCHTOWER_HTTP_API_TOKEN = "celestial-melody";

const checkResponseSchema = z.object({
  containers: z.array(z.object({ update_available: z.boolean(), error: z.string().optional() })),
});

// How Watchtower answers a request to update while an update is already running
const UPDATE_ALREADY_RUNNING_STATUS = 429;

async function requestWatchtower(path: string): Promise<Response> {
  return fetch(`${WATCHTOWER_URL}${path}`, {
    method: "POST",
    headers: { Authorization: `Bearer ${WATCHTOWER_HTTP_API_TOKEN}` },
  });
}

/**
 * Returns whether a newer image than the one running has been published
 */
export async function isSoftwareUpdateAvailable(): Promise<boolean> {
  const response = await requestWatchtower("/v1/check");
  if (!response.ok) throw new Error(`Watchtower couldn't check for an update: ${response.status}`);

  const { containers } = checkResponseSchema.parse(await response.json());

  const failedCheck = containers.find((container) => container.error);
  if (failedCheck) throw new Error(`Watchtower couldn't check for an update: ${failedCheck.error}`);

  return containers.some((container) => container.update_available);
}

/**
 * Has Watchtower swap this container over to the newest published image
 */
export async function installSoftwareUpdate(): Promise<void> {
  // Watchtower stops this container to update it, so it is asked to reply first and update afterwards
  const response = await requestWatchtower("/v1/update?async=true");

  // The new version takes minutes to download, and tapping the button again in that time asks for an update
  // that is already under way
  if (response.status === UPDATE_ALREADY_RUNNING_STATUS) return;

  if (!response.ok) throw new Error(`Watchtower couldn't start the update: ${response.status}`);
}
