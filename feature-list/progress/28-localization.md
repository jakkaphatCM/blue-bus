# 28 — Localization

Spec: [features/28-localization.md](../features/28-localization.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | Branch `feat/l10n-api`: `PUT /api/v1/auth/me/language`, optional `language` on register and Google sign-in, `provinceEn` on station refs, English ticket PDF, `docs/error-codes.json`. Merged as PR #55. |
| Client | done | Branch `feat/l10n-client`: `LanguageSwitcher` in the site header and on the sign-in pages, English provinces from `provinceEn`, sign-up language, ESLint rule `local/no-jsx-literal-text`, `error-codes.json` message test, E2E `e2e/language.spec.ts`. Merged as PR #56. |
| Backoffice | done | Branch `feat/l10n-backoffice`: `LanguageSwitcher` in the `/admin` and `/staff` top bars and on the sign-in pages, English provinces through `provinceName`/`provinceLabels`, ESLint rule, `error-codes.json` message test with `BACKOFFICE_IGNORED_*`, E2E `e2e/language.spec.ts` (own account `languageAdmin`). Merged as PR #57. |

## Decisions

Design: `.context/plans/2026-12-16-01-localization-design.md`.

- 2026-12-16: (1) Switcher style B, a globe button with the language name on desktop, globe only on mobile — matches the mockup.
- 2026-12-16: (2) Client: header left of the account menu, every page; backoffice: top bar before the role badge, plus `AuthShell` on sign-in pages — reachable before signing in.
- 2026-12-16: (3) Switching writes the app's locale cookie then `router.refresh()` — same as the profile form, no reload, client state stays.
- 2026-12-16: (4) Signed in: the language is also saved to the account after the cookie and refresh, failure only `console.warn` — the screen never waits on the API.
- 2026-12-16: (5) Guest: cookie only — nothing to save to.
- 2026-12-16: (6) Narrow route `PUT /auth/me/language` instead of widening `PATCH /auth/me` — that route replaces name, phone and language together.
- 2026-12-16: (7) Audit is tool-assisted (ESLint rule, error-code inventory) plus a visual check of risk points only — full manual review does not scale.
- 2026-12-16: (8) Sign-in: the account's language wins; registration (and Google sign-up that creates the account) stores the page language; an existing Google account keeps its language. Reverses feature 02's "register does not copy the cookie".
- 2026-12-16: (9) English province names come from the API (`provinceEn` next to every `province`, null outside the 77) — one data source, the ticket PDF reuses it instead of a second label table.

## Open items / next steps

- [x] Client (switcher, messages, audit, ESLint rule): merged (#56).
- [x] Backoffice (same): merged (#57).
- [x] Message tests read `apps/blue-bus-api/docs/error-codes.json` (both apps).
- [x] Accepted (2026-12-17), data not localized: ticket PDF, booking pages and the backoffice station list show station addresses (`address`) as the admin typed them, so a Thai address stays Thai in English (data, not localized).
- [x] Accepted (2026-12-17), data not localized: bus plates (one stored registration string, e.g. "10-1008 กรุงเทพมหานคร") stay Thai on English screens, like addresses.
- [x] Accepted (2026-12-17), by design: other devices keep their old language until the next sign-in: the account language is applied only at sign-in, so a change on one device reaches the others then.
- [ ] Emails are bilingual (Thai then English) and not routed by the account language; routing them is a follow-up.
- [x] The English half of customer emails names the route in English (2026-12-16, branch `fix/l10n-leftovers`).
  - `emailRoute` returns Thai and English strings, and the three payloads carry `RouteEN`.
  - English falls back to the Thai station name when the station has no English one, and to the stored province when it is outside the 77.
  - A payload already queued without `RouteEN` shows `Route` in both halves (`englishRoute`).
- [x] The client test "leaves a language the user picked in the form alone" was rewritten like the backoffice one: the page goes from th to en after the pick. Checked: it fails when the dirty guard is removed (2026-12-16).

## Gotchas

- `shared/thaiprovince/provinces_en.json` must keep the same order as `provinces.json`; `thaiprovince.English` indexes by Thai name.
- `apps/blue-bus-api/docs/error-codes.json` is pinned by `TestErrorCodesFile`: after adding or removing an error or field code run `go test ./shared/apperror -run TestErrorCodesFile -update`. The scan reads literals only; codes copied from a sentinel (`withField` in `hold.implem.go`, `Code: e.Code` in `payment.implem.go`) are in an explicit extra list in the test.

## Key files

- `apps/blue-bus-api/shared/apperror/codes_test.go`, `apps/blue-bus-api/docs/error-codes.json`
- `apps/blue-bus-api/shared/thaiprovince/`
- `apps/blue-bus-api/internal/usecase/auth.implem.go`
