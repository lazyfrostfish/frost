import { defineConfig } from "vite";
import react from "@vitejs/plugin-react";

export default defineConfig({
  plugins: [react()],
  server: {
    port: 5173,
    strictPort: true,
    watch: { ignored: ["**/.mygo/**", "**/build/**"] },
  },
  build: {
    // Inline icon SVGs are small; keep the chunk warning quiet.
    chunkSizeWarningLimit: 2000,
  },
});
