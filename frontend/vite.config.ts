import { defineConfig } from "vite";

export default defineConfig({
  base: "./",
  server: {
    proxy: {
      "/api": process.env.GO_API_ORIGIN || "http://127.0.0.1:8080",
    },
  },
});
