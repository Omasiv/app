import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    environment: "jsdom",
    include: ["ui/*/test/**/*.test.ts", "ui/*/test/**/*.test.tsx"],
    css: false,
    // Tests that mount the whole App import it cold and can pass 5 s when the machine is busy.
    testTimeout: 15000,
    setupFiles: ["vitest.setup.ts"],
  },
});
