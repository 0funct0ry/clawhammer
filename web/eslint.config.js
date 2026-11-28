import js from "@eslint/js";
import reactHooks from "eslint-plugin-react-hooks";
import tseslint from "typescript-eslint";

// M10.1: shipped screens must never import mock data. `src/mock/` is for tests, fixtures and the
// dev-only component gallery (src/gallery/, M10.2) only.
const noMock = {
  "no-restricted-imports": ["error", {
    patterns: [{ group: ["**/mock", "**/mock/*", "**/mock/**"], message: "web/src/mock may only be imported by tests, fixtures and the dev-only component gallery (M10.1)." }],
  }],
};

export default tseslint.config(
  { ignores: ["dist", "node_modules", "test-results", "playwright-report", "e2e/**", "conformance/**"] },
  {
    files: ["src/**/*.{ts,tsx}"],
    extends: [js.configs.recommended, ...tseslint.configs.recommended],
    plugins: { "react-hooks": reactHooks },
    rules: {
      ...reactHooks.configs.recommended.rules,
      ...noMock,
      // Pre-existing style, not part of M10.1: keep the rule set to what guards correctness.
      "@typescript-eslint/no-explicit-any": "off",
      "@typescript-eslint/no-unused-vars": ["error", { argsIgnorePattern: "^_", varsIgnorePattern: "^_" }],
      "@typescript-eslint/no-unused-expressions": "off",
      "no-empty": ["error", { allowEmptyCatch: true }],
    },
  },
  {
    // Tests, fixtures, test helpers, the mock module itself and the future gallery may use mock data.
    files: ["src/**/*.test.{ts,tsx}", "src/**/*.fixtures.ts", "src/test-utils/**", "src/test-setup.ts", "src/mock/**", "src/gallery/**"],
    rules: { "no-restricted-imports": "off" },
  },
);
