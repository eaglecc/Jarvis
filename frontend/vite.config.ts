import { resolve } from "node:path";
import { fileURLToPath } from "node:url";

import react from "@vitejs/plugin-react";
import wails from "@wailsio/runtime/plugins/vite";
import { defineConfig } from "vitest/config";

const rootDir = fileURLToPath(new URL(".", import.meta.url));
const host = process.env.WAILS_DEV_HOST;

export default defineConfig({
  plugins: [react(), wails("./bindings")],
  clearScreen: false,
  server: {
    host: host || "127.0.0.1",
    port: Number(process.env.WAILS_VITE_PORT) || 9245,
    strictPort: true,
    hmr: host
      ? {
          protocol: "ws",
          host,
          port: 9246,
        }
      : undefined,
  },
  build: {
    rollupOptions: {
      input: {
        index: resolve(rootDir, "index.html"),
        pet: resolve(rootDir, "pet.html"),
        chat: resolve(rootDir, "chat.html"),
        settings: resolve(rootDir, "settings.html"),
      },
    },
  },
  test: {
    environment: "node",
    include: ["src/**/*.test.ts"],
  },
});
