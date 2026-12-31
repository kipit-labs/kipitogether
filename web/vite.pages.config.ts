import path from "node:path";
import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

// The website (src/home), apart from the app: its stylesheet and fonts, then its pages' renderer (scripts/pages.mjs).
export default defineConfig({
  base: "/kipitogether/",
  publicDir: false,
  plugins: [react(), tailwindcss()],
  resolve: {
    alias: { "@": path.resolve(import.meta.dirname, "./src") },
  },
  build: {
    outDir: "pages",
    rolldownOptions: { input: path.resolve(import.meta.dirname, "src/home/home.css") },
  },
});
