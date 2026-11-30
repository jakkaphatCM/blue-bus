---
name: frontend-testing
description: Enforces deeploy-lab frontend testing conventions whenever writing, generating, or reviewing tests on a frontend/web client — unit tests (Vitest/Jest + Testing Library) and Playwright e2e. Use when the user says "write tests", "add tests", "add e2e tests", "test this component/hook/store", "generate tests", or before claiming any frontend work is tested/done.
license: MIT
metadata:
  author: deeploy-lab
---

# Deeploy Lab Frontend Testing

## When to Use This Skill

- Trigger: writing, generating, extending, or reviewing tests for frontend code — components, hooks, stores, utils, api/transport layers, or full user flows.
- Trigger keywords: "write tests", "add e2e tests", "test coverage", "generate tests", "is this tested".
- Also use before claiming a frontend task is "done" or "passing" — the verification rules below apply to that claim.

## Step-by-Step Instructions

1. **Detect the test stack first** — read the nearest `package.json` (test script, runner deps) and look for sibling `*.test.ts(x)` / `*.spec.ts(x)` files and an `e2e/` folder. Match the project's existing runner and file placement; don't introduce a second runner or a new folder convention.
2. **Classify what you're testing:**
   - Pure logic (mappers, validators, zod schemas, store actions, query-key factories) → unit test, no DOM.
   - Component behavior (render states, user interaction) → Testing Library, assert what the user sees.
   - Full user flow across pages/roles → Playwright e2e; check `references/e2e-playwright.md` before writing any spec.
3. **Unit conventions:**
   - Mock at the boundary, not the internals: mock the transport/api module for store & hook tests; mock the HTTP adapter (e.g. `axios-mock-adapter` on the exported instance) for api-layer tests. Never mock the function under test's own internals.
   - If a mock/real switch is behind an env flag, read the flag inside the function (not a top-level `const`) so tests can stub it per-case.
   - Cover per feature flow: happy path, sad path (API error, validation failure, 401/403), and boundary values (empty list, null/undefined, min/max).
4. **E2E conventions:** follow `references/e2e-playwright.md` — selector, waiting, and test-independence rules are non-negotiable there.
5. **Verification before any "done/passing" claim:** run the project's actual commands (typically `test`, `typecheck`, `lint` — from the correct workspace root in a monorepo) and report the real counts. Never assert tests pass without running them.

## Rules & Constraints

- Deterministic test data only — no `Math.random()`, no `Date.now()`, no generated identifiers. Fixed values, always.
- One test per behaviour, not per data point — three inputs exercising identical logic is one test, unless behaviour genuinely differs.
- Every test independent: no shared mutable state, no test-order dependence, no module-level `let`. `beforeEach` for fresh per-test setup is fine.
- Test names read like sentences describing observable behaviour ("shows the empty state when the list is empty"), grouped with `describe` per behaviour area.
- No step-narration comments inside tests (`// fill the form`, `// submit`) — names and selectors carry that meaning.
- Missing coverage found while reviewing → name each missing case concretely and provide runnable test code, not just "add more tests".

## Output Format

- New/extended test file(s) matching the project's runner and placement conventions.
- When verifying: the actual command(s) run + pasted pass/fail counts.
- When reviewing coverage: a list of concrete missing cases, each with runnable test code.

## Example

**Input:**
```
Add tests for the refund form validation in features/billing.
```

**Output:**
```
src/features/billing/utils/refund-schema.test.ts   — unit: valid input parses; each invalid field
                                                      rejects with its message; boundary (0, max amount)
Ran: pnpm --filter app test → 12 passed, 0 failed
```
