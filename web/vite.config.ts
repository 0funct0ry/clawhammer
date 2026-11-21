import { defineConfig } from "vitest/config";
import react from "@vitejs/plugin-react";
import tailwindcss from "@tailwindcss/vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    port: 5173,
    proxy: { "/api": "http://127.0.0.1:7420", "/healthz": "http://127.0.0.1:7420" },
  },
  // assetsInlineLimit 0: never inline fonts/images as data: URIs, which the CSP (font-src 'self') blocks.
  build: { outDir: "dist", emptyOutDir: true, chunkSizeWarningLimit: 600, assetsInlineLimit: 0 },
  test: {
    environment: "jsdom",
    css: { include: [/app\.css/] },
    globals: true,
    setupFiles: ["./src/test-setup.ts"],
    include: ["src/**/*.test.{ts,tsx}"],
  },
});
