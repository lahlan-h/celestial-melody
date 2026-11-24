interface Tokens {
  accessToken: string;
  refreshToken: string;
  expiresAt: number;
}

class SpotifyClient {
  private tokens: Tokens | null = null;
  private readonly clientId: string;

  constructor(clientId: string) {
    this.clientId = clientId;
  }
}
