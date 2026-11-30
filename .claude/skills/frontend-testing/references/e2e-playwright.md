# Playwright E2E — Conventions

## When to Use This Reference

- Trigger: writing, generating, or extending any Playwright e2e spec, or reviewing one for flakiness/selector quality.
- Read the project's existing `e2e/helpers.ts` (or equivalent) before writing anything — extend it, never inline a second copy of login/seeding/navigation logic.

## Output Contract (all mandatory)

1. One TypeScript spec file; related scenarios grouped with `test.describe`.
2. Every test name reads like a sentence (`'an authenticated user is redirected away from /login'`).
3. Interact with the DOM **exclusively via `data-testid`** — never CSS classes, tag names, roles, or text content. If a needed test-id doesn't exist in the app yet, list it explicitly so it can be added; do not fall back to another selector.
4. Assert observable user outcomes only: URL, visibility, text — not implementation details (network calls, store state, classnames).
5. Reusable logic (login, seeding, navigation) lives in the shared helpers module. Role/account credentials come from a typed constant (e.g. `ACCOUNTS.admin`) — never hard-coded email/password literals in specs.
6. Never `waitForTimeout` or any hard-coded sleep. Rely on auto-waiting `await expect(...)`.
7. Each test fully independent: no shared mutable state, no test-order dependence, no module-level `let`.
8. One-line comment above each `test.describe` stating the **business behaviour** under test — no decorative dividers, no step narration inside tests.
9. Minimal, precise assertions: one assertion per observable outcome, no redundant stacking.
10. Scenarios spanning multiple roles/permission levels get a **separate test per role** — written out explicitly, never generated in a loop.
11. Deterministic test data only — no `Math.random()`, `Date.now()`, or generated identifiers.
12. One test per behaviour, not per data point.

## Quick Reference

| Need | Use |
|------|-----|
| Element present | `await expect(page.getByTestId('x')).toBeVisible()` |
| Element absent | `await expect(page.getByTestId('x')).toHaveCount(0)` |
| Fresh per-test setup | `test.beforeEach` (login + navigate) — this is not shared state |
| Role-based access | one test per role, via the typed accounts constant |

## Red Flags — stop and fix

- `getByText`, `getByRole`, `locator('.class')`, `locator('button')`
- `waitForTimeout`, or `waitForLoadState` used as a sleep substitute
- `Math.random()` / `Date.now()` in test data
- A `for` loop emitting tests
- A credential string literal instead of the accounts constant
- Login steps typed inline when a `login()` helper exists
