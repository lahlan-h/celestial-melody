import { execFile } from "node:child_process";
import { promisify } from "node:util";

const run = promisify(execFile);

const HOME_PROFILE = "celestial-melody-home";
const HOTSPOT_PROFILE = "Hotspot";
const WIFI_PROFILE_TYPE = "802-11-wireless";
const WIFI_INTERFACE = "wlan0";
const STATE_CONNECTED = 100;

/**
 * Starts the Raspberry Pi's Wi-Fi hotspot (AP mode) under the HOTSPOT_PROFILE name
 */
export async function startHotspot(hotspotSsid: string, hotspotPassword: string): Promise<void> {
  await run("nmcli", [
    "device",
    "wifi",
    "hotspot",
    "ifname",
    WIFI_INTERFACE,
    "con-name",
    HOTSPOT_PROFILE,
    "ssid",
    hotspotSsid,
    "password",
    hotspotPassword,
  ]);
}

/**
 * Stops the Raspberry Pi's Wi-Fi hotspot
 */
export async function stopHotspot(): Promise<void> {
  await run("nmcli", ["connection", "down", HOTSPOT_PROFILE]);
}

/**
 * Joins a home Wi-Fi network and sets the profile name to HOME_PROFILE
 */
export async function joinNetwork(homeSsid: string, homePassword: string): Promise<void> {
  // Hotspot must be stopped first: NetworkManager won't scan in AP mode
  await run("nmcli", ["device", "wifi", "list", "--rescan", "yes"]);

  try {
    await run("nmcli", [
      "--wait",
      "30",
      "device",
      "wifi",
      "connect",
      homeSsid,
      "password",
      homePassword,
      "name",
      HOME_PROFILE,
    ]);
  } catch {
    // Remove connection immediately so hasHomeNetwork() is not affected
    await run("nmcli", ["connection", "delete", HOME_PROFILE]).catch(() => {});
    throw new Error(`Couldn't join "${homeSsid}"`);
  }
}

/**
 *  Returns true if Raspberry Pi is connected to HOME_PROFILE (note: does not return true is hotspot active)
 */
export async function isConnected(): Promise<boolean> {
  const { stdout } = await run("nmcli", [
    "-g",
    "GENERAL.STATE,GENERAL.CONNECTION",
    "device",
    "show",
    WIFI_INTERFACE,
  ]);

  const [state, profile] = stdout.trim().split("\n");
  const stateCode = parseInt(state);

  return stateCode === STATE_CONNECTED && profile !== HOTSPOT_PROFILE;
}

/**
 * Returns the ID of every saved Wi-Fi network other than the setup hotspot. A network counts as a home
 * network however it was saved, so one set up by the Raspberry Pi Imager is treated like one from the
 * setup page
 */
async function getHomeNetworkProfileIds(): Promise<string[]> {
  // Escaping is off and NAME is last, as a Wi-Fi name may itself contain nmcli's ":" separator
  const { stdout } = await run("nmcli", ["-e", "no", "-g", "UUID,TYPE,NAME", "connection", "show"]);

  return stdout
    .trim()
    .split("\n")
    .map((profile) => profile.split(":"))
    .filter(([, type, ...name]) => type === WIFI_PROFILE_TYPE && name.join(":") !== HOTSPOT_PROFILE)
    .map(([profileId]) => profileId);
}

/**
 *  Returns true if a home Wi-Fi profile is saved (joinNetwork() only keeps the profile after a successful join)
 */
export async function isHomeNetworkConfigured(): Promise<boolean> {
  return (await getHomeNetworkProfileIds()).length > 0;
}

/**
 * Returns the name of the Wi-Fi network the Pi is on
 */
export async function getHomeNetworkName(): Promise<string> {
  // Escaping is off and SSID is last, as a Wi-Fi name may itself contain nmcli's ":" separator
  const { stdout } = await run("nmcli", ["-e", "no", "-t", "-f", "ACTIVE,SSID", "device", "wifi"]);

  const activeNetwork = stdout.split("\n").find((network) => network.startsWith("yes:"));
  if (!activeNetwork) throw new Error(`${WIFI_INTERFACE} is not on a Wi-Fi network`);

  return activeNetwork.slice("yes:".length);
}

/**
 * Returns the Pi's IP address on the home Wi-Fi
 */
export async function getHomeNetworkIpAddress(): Promise<string> {
  const { stdout } = await run("nmcli", ["-g", "IP4.ADDRESS", "device", "show", WIFI_INTERFACE]);

  // nmcli prints the address with its prefix length, e.g. 192.168.1.50/24
  const [ipAddress] = stdout.trim().split("/");
  if (!ipAddress) throw new Error(`${WIFI_INTERFACE} has no IP address`);

  return ipAddress;
}

/**
 * Forgets every home Wi-Fi network, so the Pi has nothing to join until it is set up again
 */
export async function removeHomeNetworks(): Promise<void> {
  for (const profileId of await getHomeNetworkProfileIds()) {
    await run("nmcli", ["connection", "delete", "uuid", profileId]);
  }
}

/**
 * Checks whether the Pi's NetworkManager is running
 */
export async function ping(): Promise<boolean> {
  const { stdout } = await run("nmcli", ["-t", "-f", "RUNNING", "general"]);
  return stdout.trim() === "running";
}
