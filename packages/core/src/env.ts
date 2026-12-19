import "dotenv/config";
import { z } from "zod";

const schema = z.object({
  MATRIX_MIMIC: z.enum(["true", "false"]).transform((value) => value === "true"),

  WIFI_MIMIC: z.enum(["true", "false"]).transform((value) => value === "true"),

  SPOTIFY_CLIENT_ID: z.string().min(1),
  SPOTIFY_CLIENT_SECRET: z.string().min(1),
  SPOTIFY_REDIRECT_URI: z.url(),

  HOTSPOT_SSID: z.string().min(1).max(32),
  HOTSPOT_PASSWORD: z.string().min(8).max(63), // WPA2 passwords must be 8 to 63 characters

  RECORD_REVOLUTIONS_PER_MINUTE: z.coerce.number().positive(),

  PORT: z.coerce.number().int().min(1).max(65535),
});

// Crashes at startup
export const env = schema.parse(process.env);
