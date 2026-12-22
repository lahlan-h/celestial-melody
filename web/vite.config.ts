import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

const PORT = Number(process.env.PORT ?? 5180);
// The mock by default; http://localhost:8080 is the real app under `make dev`
const API_URL = process.env.API_URL ?? "http://localhost:5190";

export default defineConfig({
  plugins: [react()],
  // The app serves the files from wherever it is reached, so no address is built in
  base: "./",
  build: {
    outDir: "../internal/webui/dist",
    emptyOutDir: true,
    // The page's security policy allows no inline scripts or styles; images stay cacheable files too
    assetsInlineLimit: 0,
  },
  server: {
    port: PORT,
    strictPort: true,
    proxy: {
      "/api": {
        target: API_URL,
        configure: (proxy) => {
          // An API that is down must look like a display that is down, not like a server that answers 500
          proxy.on("error", (_error, _request, response) => response.destroy());
        },
      },
    },
  },
  test: {
    environment: "jsdom",
    environmentOptions: { jsdom: { url: "http://celestial.local/" } },
    include: ["src/**/*.test.{ts,tsx}", "mock/**/*.test.ts"],
  },
});
