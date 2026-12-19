import { env } from "./env";

import { randomUUID } from "node:crypto";
import { z } from "zod";
import { readConfig, updateConfig } from "./config";

const AUTHORIZE_URL = "https://accounts.spotify.com/authorize";
const TOKEN_URL = "https://accounts.spotify.com/api/token";
const CURRENTLY_PLAYING_URL = "https://api.spotify.com/v1/me/player/currently-playing";
const PROFILE_URL = "https://api.spotify.com/v1/me";
const SCOPE = "user-read-currently-playing";

const tokenResponseSchema = z.object({
  access_token: z.string(),
  refresh_token: z.string().optional(),
  expires_in: z.number(),
});

const currentlyPlayingResponseSchema = z.object({
  is_playing: z.boolean(),
  item: z.object({ album: z.object({ images: z.array(z.object({ url: z.string() })) }) }).nullable(),
});

const profileResponseSchema = z.object({ id: z.string(), display_name: z.string().nullable() });

interface Tokens {
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
}

export interface Playback {
  albumArtUrl: string;
  isPlaying: boolean;
}

class SpotifyClient {
  private tokens: Tokens | null = null;
  private pendingLoginState: string | null = null;
  private readonly clientId: string;
  private readonly clientSecret: string;
  private readonly redirectUri: string;

  constructor(clientId: string, clientSecret: string, redirectUri: string) {
    this.clientId = clientId;
    this.clientSecret = clientSecret;
    this.redirectUri = redirectUri;

    // A saved refresh token is a login from an earlier run; expiresAt 0 fetches its access token on first use
    const { spotifyRefreshToken: refreshToken } = readConfig();
    if (refreshToken) this.tokens = { accessToken: "", refreshToken, expiresAt: 0 };
  }

  isLoggedIn(): boolean {
    return this.tokens !== null;
  }

  /**
   * Returns the Spotify page that asks the user to approve this device
   */
  createLoginUrl(deviceOrigin: string): string {
    // The redirect URI's relay page reads deviceOrigin to find its way back to this device
    this.pendingLoginState = JSON.stringify({ deviceOrigin, nonce: randomUUID() });

    const query = new URLSearchParams({
      response_type: "code",
      client_id: this.clientId,
      scope: SCOPE,
      redirect_uri: this.redirectUri,
      state: this.pendingLoginState,
    });

    return `${AUTHORIZE_URL}?${query}`;
  }

  /**
   * Swaps the code Spotify sent back for tokens, which logs the device in
   */
  async completeLogin(authorizationCode: string, state: string): Promise<void> {
    if (this.pendingLoginState === null || state !== this.pendingLoginState) {
      throw new Error("Spotify login was not started by this device");
    }
    this.pendingLoginState = null;

    await this.requestTokens({
      grant_type: "authorization_code",
      code: authorizationCode,
      redirect_uri: this.redirectUri,
    });
  }

  /**
   * Returns what the user is listening to, or null when there is nothing to show
   */
  async getPlayback(): Promise<Playback | null> {
    const response = await fetch(CURRENTLY_PLAYING_URL, {
      headers: { Authorization: `Bearer ${await this.getAccessToken()}` },
    });

    // 204 is Spotify's reply when nothing is playing
    if (response.status === 204) return null;
    if (!response.ok) throw new Error(`Spotify playback request failed: ${response.status}`);

    const { is_playing, item } = currentlyPlayingResponseSchema.parse(await response.json());

    // Only tracks have an item, and a track from the user's local files has no album art
    const smallestAlbumArt = item?.album.images.at(-1);
    if (!smallestAlbumArt) return null;

    return { albumArtUrl: smallestAlbumArt.url, isPlaying: is_playing };
  }

  /**
   * Returns the name on the Spotify account the display is linked to
   */
  async getAccountName(): Promise<string> {
    const response = await fetch(PROFILE_URL, {
      headers: { Authorization: `Bearer ${await this.getAccessToken()}` },
    });

    if (!response.ok) throw new Error(`Spotify profile request failed: ${response.status}`);

    const { id, display_name } = profileResponseSchema.parse(await response.json());

    // An account that never chose a display name only has its ID
    return display_name ?? id;
  }

  private async getAccessToken(): Promise<string> {
    if (this.tokens === null) throw new Error("Spotify is not logged in");

    if (Date.now() >= this.tokens.expiresAt) {
      await this.requestTokens({ grant_type: "refresh_token", refresh_token: this.tokens.refreshToken });
    }

    return this.tokens.accessToken;
  }

  private async requestTokens(grant: Record<string, string>): Promise<void> {
    const credentials = Buffer.from(`${this.clientId}:${this.clientSecret}`).toString("base64");

    const response = await fetch(TOKEN_URL, {
      method: "POST",
      headers: { Authorization: `Basic ${credentials}` },
      body: new URLSearchParams(grant),
    });

    if (!response.ok) {
      // 400 is Spotify's reply once the user has taken away the display's access, and no retry brings it back
      if (response.status === 400 && grant.grant_type === "refresh_token") this.forgetLogin();

      throw new Error(`Spotify token request failed: ${response.status}`);
    }

    const { access_token, refresh_token, expires_in } = tokenResponseSchema.parse(await response.json());

    // A refresh only comes back with a refresh token when Spotify has replaced the old one
    const refreshToken = refresh_token ?? this.tokens?.refreshToken;
    if (!refreshToken) throw new Error("Spotify login did not return a refresh token");
    if (refresh_token) updateConfig({ spotifyRefreshToken: refresh_token });

    this.tokens = { accessToken: access_token, refreshToken, expiresAt: Date.now() + expires_in * 1000 };
  }

  private forgetLogin(): void {
    this.tokens = null;
    updateConfig({ spotifyRefreshToken: undefined });
  }
}

export const spotify = new SpotifyClient(
  env.SPOTIFY_CLIENT_ID,
  env.SPOTIFY_CLIENT_SECRET,
  env.SPOTIFY_REDIRECT_URI,
);
