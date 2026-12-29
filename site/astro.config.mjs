import { defineConfig } from "astro/config";
import sitemap from "@astrojs/sitemap";

export default defineConfig({
  site: "https://omasiv.com",
  integrations: [sitemap()],
  markdown: { shikiConfig: { themes: { light: "github-light-high-contrast", dark: "github-dark" } } },
});
