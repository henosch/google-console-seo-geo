import { defineConfig } from "astro/config";
import node from "@astrojs/node";

// BASE_PATH (build time) serves the app under a subpath, e.g. /seo behind a reverse proxy.
// SITE_URL (optional) sets canonical/sitemap URLs. Defaults keep the original root behaviour.
export default defineConfig({
  base: process.env.BASE_PATH || "/",
  ...(process.env.SITE_URL ? { site: process.env.SITE_URL } : {}),
  output: "server",
  adapter: node({
    mode: "standalone",
  }),
  server: {
    port: 4321,
  },
  vite: {
    server: {
      proxy: {
        "/api": {
          target: "http://localhost:8080",
          changeOrigin: true,
          timeout: 0,
          proxyTimeout: 0,
        },
      },
    },
  },
});
