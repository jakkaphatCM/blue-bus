# 02 — User profile

Spec: [features/02-user-profile.md](../features/02-user-profile.md)
Last updated: 2026-12-15

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PRs #52/#53/#54) | Branch `feat/auth-profile-api`: `PATCH /api/v1/auth/me`, `POST /api/v1/auth/me/password`, migration 000025. |
| Client | done, merged (PRs #52/#53/#54) | Branch `feat/auth-profile-client`: `/account` forms, checkout phone prefill, locale cookie at sign-in, `session.update`; E2E `e2e/profile.spec.ts`. |
| Backoffice | done, merged (PRs #52/#53/#54) | Branch `feat/auth-profile-backoffice`: `/admin/profile`, `/staff/profile`, header name link and mobile menu item, own locale cookie `bluebus-bo.locale`; E2E `e2e/profile.spec.ts` (own seeded account `profileStaff`). |

## Decisions

Design: `.context/plans/2026-12-15-03-user-profile-design.md`.

- 2026-12-15: Client and backoffice both get the page, one API — the spec gives profile and password change to all roles.
- 2026-12-15: The account's language is the source of truth; saving writes the locale cookie, sign-in sets it from the account — one value across devices, and feature 28's switcher writes the same field.
- 2026-12-15: Checkout prefills the phone from the profile only when there is no saved draft, and never writes back — people book for others.
- 2026-12-15: Two stacked cards, no confirm-password field, "Saved" note instead of a toast, save disabled until dirty (mockup frames 1-6).
- 2026-12-15: A password change keeps the calling session and revokes the others (`RevokeAllForUserExcept`) — matches the spec literally with no token swap in the frontends. Rejected: revoke all and return fresh tokens (token-swap path in both apps, sign-out if the response is lost).
- 2026-12-15: A Google-only account gets `409 PASSWORD_NOT_SET` and sets a first password only through the reset email (D9) — a device left signed in must not give a stranger a permanent password login.
- 2026-12-15: `users.language` is nullable; NULL follows the current cookie, sign-in writes the cookie only when set, register and Google sign-up do not copy it (superseded by feature 28 decision 8: a new account stores the page language).
- 2026-12-15: Other devices pick up a language change at their next sign-in, and a name change at their next token refresh — no cookie write on refresh.
- 2026-12-15 (API): both routes lock the `users` row first and refuse an inactive account with `UNAUTHORIZED` under that lock (a deactivation racing the write wins). `ChangePassword` also invalidates unused reset tokens (a mailed link cannot undo it) and clears the login block.
- 2026-12-15 (backoffice): own locale cookie `bluebus-bo.locale` (landed; D11's note in progress 01 updated), because both apps share the `localhost` cookie jar and the account's language now drives the cookie. Sign-in sets it from the account via `events.signIn`, as in the client.
- 2026-12-15 (backoffice): jsdom and Testing Library are new backoffice test devDeps too (same versions as the client), for the interactive form tests.
- 2026-12-15 (client): the sign-in locale cookie is written by Auth.js `events.signIn` (credentials and Google), the primary approach; the E2E test with a fresh browser context proves it, so the client-effect fallback was not needed. `next/headers` is imported lazily inside the event: `auth.ts` also reaches the client graph through the lazy `import("@/auth")` in `service/api.ts`, and a top-level import failed the dev build.
- 2026-12-15 (client): jsdom and Testing Library are new client test deps, because the interactive form tests (profile, password card) need a DOM.
- 2026-12-15 (API): CORS now exposes `Retry-After`, so the client can show minutes on a 429.

## Open items / next steps

- [x] Client PR (`/account`, checkout prefill, locale cookie at sign-in, `session.update`).
- [x] Backoffice PR (profile pages, header link, mobile menu item, own locale cookie).
- [ ] Password-change notification email (not in spec).
- [ ] Language on other devices before their next sign-in (feature 28 may revisit).
- [x] Feature 28 switcher route: now `PUT /api/v1/auth/me/language` (narrow route, feature 28 decision 6).

## Gotchas

- The auth middleware's user row (`authContextSelect` in `session.implem.go`) feeds `/me` and the refresh response, so it had to gain `u_phone` and `u_language`. Any future `users` column a frontend needs must be added there too.
- `CURRENT_PASSWORD_INVALID` is also the answer when the hash changed between the verify and the lock (a reset or Google link committed meanwhile), so the frontend copy must not accuse the user; the attempt does not count toward the limit.

## Key files

- `apps/blue-bus-api/internal/usecase/auth.implem.go`
- `apps/blue-bus-api/internal/repository/{user,session}.implem.go`
- `apps/blue-bus-api/migrations/000025_user_profile.up.sql`
- `apps/blue-bus-api/routers/auth_integration_test.go`
