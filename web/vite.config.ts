// Builds the interface into dist/, which the Go binary embeds.
import { fileURLToPath } from "node:url";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vitest/config";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  resolve: { alias: { "@": fileURLToPath(new URL("./src", import.meta.url)) } },
  // The strict content security policy allows no inline scripts or fonts.
  build: { assetsInlineLimit: 0, modulePreload: { polyfill: false } },
  // For `npm run dev`: a local F12 with its self-signed certificate.
  server: { proxy: { "/api": { target: "https://127.0.0.1:8181", secure: false } } },
  test: { environment: "jsdom", setupFiles: "src/test-setup.ts", restoreMocks: true },
});
