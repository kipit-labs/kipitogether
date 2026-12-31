import { existsSync, readFileSync } from "node:fs";
import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// No VERSION before the first release.
const versionFile = path.resolve(import.meta.dirname, "../VERSION");
const version = existsSync(versionFile) ? readFileSync(versionFile, "utf8").trim() : "dev";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  define: {
    __APP_VERSION__: JSON.stringify(version),
  },
  resolve: {
    alias: { "@": path.resolve(import.meta.dirname, "./src") },
  },
  server: {
    // Keep the browser's Host: the API refuses mutations whose Origin differs.
    proxy: { "/api": { target: "http://localhost:8080", changeOrigin: false } },
  },
});
