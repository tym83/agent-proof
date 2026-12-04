// agent-proof ESLint flat config for logic-heavy TypeScript apps.
// Sources: research/02-clean-code.md (TS1-TS6, G12, G13) and
// research/04-testing-pyramid.md (sections L, M; rules 5, 8, 9).
// Dependencies: eslint, @eslint/js, typescript-eslint, @vitest/eslint-plugin,
// eslint-plugin-playwright, @eslint-community/eslint-plugin-eslint-comments.

import js from "@eslint/js";
import comments from "@eslint-community/eslint-plugin-eslint-comments/configs";
import vitest from "@vitest/eslint-plugin";
import { defineConfig, globalIgnores } from "eslint/config";
import playwright from "eslint-plugin-playwright";
import tseslint from "typescript-eslint";

// Adjust these globs to the repository layout.
const unitTests = ["**/*.{test,spec}.{ts,tsx}"];
const e2eTests = ["e2e/**/*.ts", "tests/e2e/**/*.ts"];
const configFiles = ["*.config.{ts,mts,js,mjs}"];

export default defineConfig(
  globalIgnores(["dist/**", "coverage/**", "playwright-report/**", "test-results/**"]),

  js.configs.recommended,
  tseslint.configs.strictTypeChecked,
  tseslint.configs.stylisticTypeChecked,
  comments.recommended,

  {
    languageOptions: { parserOptions: { projectService: true } },
    // A disable comment that no longer suppresses anything is an error (G12).
    linterOptions: { reportUnusedDisableDirectives: "error" },
    rules: {
      // Complexity instead of line counts (G2).
      complexity: ["error", 15],
      "max-depth": ["error", 4],
      // Diagnostics go through a logger or to stderr, not stray console.log calls.
      "no-console": ["error", { allow: ["warn", "error"] }],
      // Named exports only (TS4); config files are exempted below.
      "no-restricted-syntax": [
        "error",
        { selector: "ExportDefaultDeclaration", message: "Use a named export." },
      ],
      // Exhaustive unions instead of booleans and strings (TS3).
      "@typescript-eslint/switch-exhaustiveness-check": "error",
      "@typescript-eslint/strict-boolean-expressions": "error",
      // Parse untrusted data at the boundary instead of casting it (TS1).
      "@typescript-eslint/consistent-type-assertions": ["error", { assertionStyle: "never" }],
      // Every suppression names the rule and says why (G12).
      "@eslint-community/eslint-comments/require-description": ["error", { ignore: [] }],
      "@eslint-community/eslint-comments/no-unlimited-disable": "error",
      "@typescript-eslint/ban-ts-comment": [
        "error",
        { "ts-expect-error": "allow-with-description", minimumDescriptionLength: 10 },
      ],
    },
  },

  {
    files: configFiles,
    rules: { "no-restricted-syntax": "off" },
  },

  // Plain JavaScript files (this config, scripts) are outside tsconfig, so no type-aware rules.
  {
    files: ["**/*.{js,mjs,cjs}"],
    extends: [tseslint.configs.disableTypeChecked],
  },

  // Vitest: no skipped or focused tests, every test asserts (research/04 rules 8, 9).
  {
    files: unitTests,
    ignores: e2eTests,
    plugins: { vitest },
    rules: {
      ...vitest.configs.recommended.rules,
      "vitest/expect-expect": "error",
      "vitest/no-disabled-tests": "error",
      "vitest/no-focused-tests": "error",
      "vitest/no-conditional-expect": "error",
      "vitest/no-conditional-in-test": "error",
      "vitest/valid-title": "error",
      // Test doubles legitimately cast partial objects.
      "@typescript-eslint/consistent-type-assertions": "off",
    },
  },

  // Playwright: web-first assertions, no fixed waits, no skipped or focused tests
  // (research/04 section L and rule 5).
  {
    ...playwright.configs["flat/recommended"],
    files: e2eTests,
    rules: {
      ...playwright.configs["flat/recommended"].rules,
      "playwright/no-skipped-test": "error",
      "playwright/no-focused-test": "error",
      "playwright/no-wait-for-timeout": "error",
      "playwright/no-wait-for-selector": "error",
      "playwright/prefer-web-first-assertions": "error",
      "playwright/no-conditional-in-test": "error",
      "playwright/expect-expect": "error",
      "playwright/no-force-option": "error",
      "playwright/no-networkidle": "error",
    },
  },
);
