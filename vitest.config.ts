import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "jsdom",
    include: ["ui/*/test/**/*.test.ts", "ui/*/test/**/*.test.tsx"],
    css: false,
    setupFiles: ["vitest.setup.ts"],
  },
});
