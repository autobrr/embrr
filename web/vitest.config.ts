import { defineConfig } from "vitest/config";

// The protocol code runs on Web Crypto, which Node has as globalThis.crypto, so the tests need no
// DOM.
export default defineConfig({
  test: {
    environment: "node",
    include: ["test/**/*.test.ts"],
  },
});
