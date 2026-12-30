import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";
import { demoApps } from "./dev/demo.ts";

export default defineConfig({
  plugins: [react(), demoApps()],
  server: {
    proxy: { "/v1": "http://127.0.0.1:7070" },
  },
});
