import { defineConfig } from "e2e";
import { web } from "@e2e-dev/web";

export default defineConfig({
  tests: "tests/*.e2e.ts",
  targets: [
    {
      name: "chromium",
      engine: web({ browser: "chromium", viewport: { width: 1280, height: 720 } }),
      app: {
        url: "http://127.0.0.1:0/sf2-themes/",
        command: {
          executable: "aube",
          args: ["run", "preview", "--", "--host", "127.0.0.1", "--port", "{port}", "--ignore-lock"],
        },
      },
    },
  ],
});
