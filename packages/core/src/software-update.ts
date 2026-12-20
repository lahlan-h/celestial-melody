import { request } from "node:http";
import type { SoftwareUpdateInstallState } from "@celestial-melody/types";
import { z } from "zod";
import rootPackage from "../../../package.json" with { type: "json" };
import { readConfig, updateConfig } from "./config";

// Each release is tagged with the root package.json's version (see "Releasing a version" in the README)
export const SOFTWARE_VERSION = rootPackage.version;

// Watchtower runs beside this container and publishes its API on the Pi's own address (see compose.yaml)
const WATCHTOWER_URL = "http://127.0.0.1:8080";
// Matches the token in compose.yaml
const WATCHTOWER_HTTP_API_TOKEN = "celestial-melody";

// How Watchtower answers a request to update while an update is already running
const UPDATE_ALREADY_RUNNING_STATUS = 429;
const UPDATE_RETRY_MS = 30_000;

const checkResponseSchema = z.object({
  containers: z.array(z.object({ update_available: z.boolean(), error: z.string().optional() })),
});

interface WatchtowerResponse {
  status: number;
  body: string;
}

const sleep = (ms: number) => new Promise((resolve) => setTimeout(resolve, ms));
const isOk = ({ status }: WatchtowerResponse) => status >= 200 && status < 300;

export class SoftwareUpdater {
  private readonly watchtowerUrl: string;
  private readonly watchtowerApiToken: string;
  private installState: SoftwareUpdateInstallState = "not-installing";

  constructor(watchtowerUrl: string, watchtowerApiToken: string) {
    this.watchtowerUrl = watchtowerUrl;
    this.watchtowerApiToken = watchtowerApiToken;

    // An install ends by restarting the display, so how the last one went is worked out here, on the way
    // back up. Coming up on the version the install started from means it was cut short
    const { softwareVersionBeforeUpdate } = readConfig();
    if (softwareVersionBeforeUpdate === undefined) return;

    updateConfig({ softwareVersionBeforeUpdate: undefined });
    this.installState = softwareVersionBeforeUpdate === SOFTWARE_VERSION ? "failed" : "installed";
  }

  /**
   * Returns whether an install is under way, or how the last one ended
   */
  getInstallState(): SoftwareUpdateInstallState {
    return this.installState;
  }

  /**
   * Returns whether a newer image than the one running has been published
   */
  async isUpdateAvailable(): Promise<boolean> {
    const response = await this.post("/v1/check");
    if (!isOk(response)) throw new Error(`Watchtower couldn't check for an update: ${response.status}`);

    const { containers } = checkResponseSchema.parse(JSON.parse(response.body));

    const failedCheck = containers.find((container) => container.error);
    if (failedCheck) throw new Error(`Watchtower couldn't check for an update: ${failedCheck.error}`);

    return containers.some((container) => container.update_available);
  }

  /**
   * Has Watchtower swap this container over to the newest published image. Installing stops this
   * container, so this never returns: it only ever throws, with why the update wasn't installed
   */
  async install(): Promise<never> {
    this.installState = "installing";
    updateConfig({ softwareVersionBeforeUpdate: SOFTWARE_VERSION });

    try {
      let response = await this.post("/v1/update");

      // Watchtower turns an update away while another is running, which is one this display started before
      // it last restarted. How that one ends is only known by asking again once it is over
      while (response.status === UPDATE_ALREADY_RUNNING_STATUS) {
        await sleep(UPDATE_RETRY_MS);
        response = await this.post("/v1/update");
      }

      // Watchtower answers once the update is over, and a container it updated isn't here to be answered
      throw new Error(`Watchtower didn't update the display: ${response.status} ${response.body}`);
    } finally {
      this.installState = "failed";
      updateConfig({ softwareVersionBeforeUpdate: undefined });
    }
  }

  /**
   * Sends Watchtower a request and waits for its answer for as long as that takes. fetch() gives up after
   * five minutes, and Watchtower only answers a request to update once the download is over
   */
  private post(path: string): Promise<WatchtowerResponse> {
    return new Promise((resolve, reject) => {
      const url = `${this.watchtowerUrl}${path}`;
      const headers = { Authorization: `Bearer ${this.watchtowerApiToken}` };

      const watchtowerRequest = request(url, { method: "POST", headers }, (response) => {
        let body = "";
        response.setEncoding("utf8");
        response.on("data", (chunk) => (body += chunk));
        response.on("end", () => resolve({ status: response.statusCode!, body }));
        response.on("error", reject);
      });

      watchtowerRequest.on("error", reject);
      watchtowerRequest.end();
    });
  }
}

export const softwareUpdater = new SoftwareUpdater(WATCHTOWER_URL, WATCHTOWER_HTTP_API_TOKEN);
