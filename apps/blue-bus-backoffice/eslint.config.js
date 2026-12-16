// deeploy-lab ESLint floor per frontend-module/references/tooling-decision.md:
// type-aware strict + stylistic, jsx-a11y strict, no default exports, import seam,
// type-only imports.
import tseslint from "typescript-eslint";
import jsxA11y from "eslint-plugin-jsx-a11y";
import { rule as noJsxLiteralText } from "./eslint-rules/no-jsx-literal-text.js";

export default tseslint.config(
  {
    ignores: [
      ".next/",
      "out/",
      "node_modules/",
      "next-env.d.ts",
      "playwright-report/",
      "test-results/",
    ],
  },
  tseslint.configs.strictTypeChecked,
  tseslint.configs.stylisticTypeChecked,
  jsxA11y.flatConfigs.strict,
  {
    languageOptions: {
      parserOptions: { projectService: true, tsconfigRootDir: import.meta.dirname },
    },
    rules: {
      "@typescript-eslint/consistent-type-imports": ["error", { fixStyle: "inline-type-imports" }],
      // Allow async/promise-returning handlers on JSX attributes (onSubmit,
      // onClick) — otherwise RHF's `onSubmit={handleSubmit(fn)}` needs a
      // verbose void-wrap. Non-JSX void-return positions are still checked.
      "@typescript-eslint/no-misused-promises": [
        "error",
        { checksVoidReturn: { attributes: false } },
      ],
      "no-restricted-syntax": [
        "error",
        {
          selector: "ExportDefaultDeclaration",
          message: "Use named exports only (deeploy-lab convention).",
        },
        {
          selector: "ExportNamedDeclaration > ExportSpecifier[exported.name='default']",
          message: "Use named exports only (deeploy-lab convention).",
        },
      ],
      // import seam: all network access goes through src/service/
      "no-restricted-imports": [
        "error",
        {
          paths: [
            {
              name: "axios",
              message:
                "Import from @/service/* instead — network access goes through the service layer.",
            },
          ],
          patterns: [
            {
              // A feature may also publish `server.ts`: a second barrel with
              // only server-safe exports (no "use client" components), for
              // src/auth.ts and src/proxy.ts. Every other deep path stays
              // blocked.
              group: ["@/features/*/*", "!@/features/*/server"],
              message:
                "Import via the feature barrel (@/features/<name>, or @/features/<name>/server for server-only code); internal files use relative paths.",
            },
          ],
        },
      ],
    },
  },
  {
    files: ["*.config.ts", "*.config.js", "*.config.mjs", "scripts/*.mjs", "eslint-rules/**/*.js"],
    extends: [tseslint.configs.disableTypeChecked],
    languageOptions: { parserOptions: { projectService: false, project: null } },
  },
  {
    // Framework files Next.js REQUIRES as default exports — route files and
    // configs. The named-exports rule stays on everywhere else.
    files: [
      "next.config.ts",
      "postcss.config.mjs",
      "vitest.config.ts",
      "eslint.config.js",
      "commitlint.config.js",
      "playwright.config.ts",
      // Playwright loads globalSetup through the module's default export.
      "e2e/global-setup.ts",
      "src/app/**/page.tsx",
      "src/app/**/layout.tsx",
      "src/app/**/template.tsx",
      "src/app/**/loading.tsx",
      "src/app/**/error.tsx",
      "src/app/**/not-found.tsx",
      "src/app/**/route.ts",
      // next-intl loads its request config through the plugin's default export.
      "src/i18n/request.ts",
    ],
    rules: { "no-restricted-syntax": "off" },
  },
  {
    files: ["src/service/**"],
    rules: { "no-restricted-imports": "off" },
  },
  {
    // Human-readable text lives in messages/{th,en}.json (feature 28).
    files: ["src/**/*.tsx"],
    ignores: ["**/*.test.tsx"],
    plugins: { local: { rules: { "no-jsx-literal-text": noJsxLiteralText } } },
    rules: { "local/no-jsx-literal-text": ["error", { allow: ["Blue Bus"] }] },
  },
);
