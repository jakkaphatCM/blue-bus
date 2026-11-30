# Repo Tooling (hooks, lint, format) — Decision

## When to Use This Reference

- Trigger: initializing a frontend repo, or adding/reviewing repo tooling — git hooks, commit linting, formatting, ESLint config.
- Use before the first commit lands on a new project, or when the user asks "ควรมี husky/commitlint ไหม", "set up lint-staged", "add pre-commit hooks".

## Decision

1. **Nothing specified** (new repo, no tooling instructed)
   → Install the full set: **husky + commitlint + lint-staged + prettier**, wired as below. This is the deeploy-lab default — a repo without commit hooks drifts immediately.

2. **Repo already has a hook manager or CI-enforced lint**
   → Extend what exists; don't add a second hook manager alongside it.

## Package manager — pnpm, enforced

**pnpm is mandatory for all deeploy-lab frontend repos.** Not a preference — wired so other managers physically fail:

```jsonc
// package.json
{
  "packageManager": "pnpm@10.6.1",            // pin exact version (corepack reads this)
  "scripts": {
    "preinstall": "npx only-allow pnpm"        // npm/yarn install → exit 1, no node_modules
  }
}
```

- `npm install` in a repo wired like this exits 1 with "Use pnpm install for installation in this project" and installs nothing (verified).
- Commit `pnpm-lock.yaml`. `package-lock.json` / `yarn.lock` must not exist — delete on sight and add both to `.gitignore` so they can't sneak back.
- All scripts, docs, and CI use pnpm commands (`pnpm test`, `pnpm lint`); monorepos run from the workspace root with `pnpm --filter <pkg> <script>`.
- Existing repo on npm/yarn: migrate in one dedicated commit — `pnpm import` (converts the old lockfile), delete the old lockfile, add the two fields above.

## Standard wiring

- `husky` with two hooks:
  - `commit-msg` → `pnpm exec commitlint --edit "$1"`
  - `pre-commit` → `pnpm exec lint-staged`
- `lint-staged` in `package.json`: `*.{ts,tsx,js,jsx}` → `prettier --write` + `eslint --fix`; `*.{json,md,yml,yaml}` → `prettier --write`.
- `commitlint.config.js`: validates the deeploy-lab format `<type> : <module> :: <task>` (per the git-conventions skill) with Conventional Commits principles, via a custom `parserPreset` — do **not** extend `@commitlint/config-conventional` (its parser expects `type(scope): subject`). Tested reference config:

  ```js
  /** @type {import('@commitlint/types').UserConfig} */
  export default {
    parserPreset: {
      parserOpts: {
        // deeploy-lab format: <type> : <module> :: <task>
        headerPattern: /^(\w+) : ([\w-]+) :: (.+)$/,
        headerCorrespondence: ['type', 'scope', 'subject'],
      },
    },
    rules: {
      'header-max-length': [2, 'always', 100],
      'type-enum': [2, 'always',
        ['feat', 'fix', 'chore', 'docs', 'refactor', 'test', 'perf', 'ci', 'build', 'style', 'revert']],
      'type-empty': [2, 'never'],
      'scope-empty': [2, 'never'],
      'subject-empty': [2, 'never'],
      'subject-case': [2, 'never', ['sentence-case', 'start-case', 'pascal-case', 'upper-case']],
      // optional per repo: pin modules with
      // 'scope-enum': [2, 'always', ['billing', 'auth', 'checkout', ...]],
    },
  };
  ```

  A header that doesn't match `headerPattern` (wrong spacing, single colon, standard `type(scope):` syntax) parses to empty type/scope/subject and fails those rules — that error signature means "fix the separator/spacing".
- **Monorepo where the git root is above the workspace**: hooks won't fire from the subfolder — set `"prepare": "cd .. && git config core.hooksPath <workspace>/.husky"` (adjust paths) so git finds them.

## ESLint essentials (flat config)

Beyond the framework preset, these rules are the deeploy-lab floor:

- **Type-aware strict**: `strictTypeChecked` + `stylisticTypeChecked` (typescript-eslint), `projectService: true`. No `any`.
- **Accessibility**: `eslint-plugin-jsx-a11y` at **strict** level, repo-wide. Two known adjustments:
  - Design-system form primitives (wrapped Radix `Checkbox`, `Input`, …) must be declared in `jsx-a11y/label-has-associated-control` → `controlComponents`, or every `<label>` wrap false-positives.
  - A narrow carve-out for `components/ui/**` primitives only (empty-heading/anchor/label rules) — primitives get filled by consumers; the app code itself gets no carve-out.
- **No default exports** (named exports only): enforce with `no-restricted-syntax` on `ExportDefaultDeclaration` (plus `export { x as default }`), with an exception block for config files that require `export default` (vite/vitest/playwright configs).
- **Import seam** (when the project has a data-access/service layer): `no-restricted-imports` banning the underlying SDK/client packages from app code, with a message pointing at the sanctioned layer. This is how "all network access goes through `src/service/`" (per fetching-decision.md) stays true after the first week.
- **Feature barrel enforcement**: `no-restricted-imports` with `patterns: [{ group: ["@/features/*/*"], message: "Import via the feature barrel (@/features/<name>)." }]` — outside code reaches a feature only through its `index.ts`; files inside a feature use relative paths so the rule doesn't bite them.
- **Type-only imports**: `@typescript-eslint/consistent-type-imports` with inline style.
- **Async JSX handlers**: `@typescript-eslint/no-misused-promises` with `checksVoidReturn: { attributes: false }` — lets `onSubmit={handleSubmit(fn)}` / async `onClick` stay idiomatic while promise-to-void misuse elsewhere is still caught.

## Rules & Constraints

- Hooks are installed dev-tooling, not documentation — "we follow conventional commits" without commitlint enforcing it is not this decision satisfied.
- Never bypass hooks (`--no-verify`) unless the user explicitly asks — same rule as git-conventions.
- Generated files (route trees, generated SDKs) go in ESLint `ignores`, not rule-by-rule disables.
