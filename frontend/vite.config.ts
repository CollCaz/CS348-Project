import tailwindcss from "@tailwindcss/vite";
import react from "@vitejs/plugin-react";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [react(), tailwindcss()],
  server: {
    strictPort: true,
    cors: false,
    proxy: {
      "/api": {
        target: "http://app:8080",
        configure(proxy) {
          // Vite logs the request URL when the backend is unreachable.
          proxy.on("error", (_error, request) => {
            if (request.url?.startsWith("/api/tracking/")) {
              request.url = "/api/tracking/{reference}";
            }
          });
        },
      },
    },
  },
});
