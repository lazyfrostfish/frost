import { defineConfig } from "mygo-cli";

export default defineConfig({
  name: "Orbit",
  identifier: "dev.orbit.ide",
  version: "1.0.0",
  devUrl: "http://localhost:5173",
  devCommand: "npm run dev:web",
  buildCommand: "npm run build:web",
  frontendDist: "dist",
  bindings: "src/mygo.ts",
  out: "build",
});
