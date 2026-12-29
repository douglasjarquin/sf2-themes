import { defineConfig } from "astro/config";

export default defineConfig({
  base: "/sf2-themes",
  build: {
    inlineStylesheets: "always",
  },
  output: "static",
  site: "https://douglasjarquin.github.io"
});
