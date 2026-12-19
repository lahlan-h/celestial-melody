// Stands in for wifi.ts on machines without NetworkManager (e.g. a MacBook)

let connected = false;

export const ping = async () => true;

export const isConnected = async () => connected;

export const isHomeNetworkConfigured = async () => connected;

export const getHomeNetworkIpAddress = async () => "127.0.0.1";

export const getHomeNetworkName = async () => "Mimic Wi-Fi";

export const startHotspot = async (_ssid: string, _password: string) => {};

export const stopHotspot = async () => {};

export const removeHomeNetworks = async () => {
  connected = false;
};

export const joinNetwork = async (_ssid: string, _password: string) => {
  //throw new Error("wifi-mimic: simulated join failure");
  connected = true;
};
