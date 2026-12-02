# 01 — Authentication

Spec: [features/01-authentication.md](../features/01-authentication.md)
Last updated: 2026-12-02

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | AUTH-01..07 endpoints under `/api/v1/auth`, session middleware, role guard, `create-user` command. |
| Client | done (manual Google check pending — run by user) | Login, register, forgot/reset, `/account`, header user menu, Google via Auth.js, `proxy.ts` guard; unit tests plus Playwright E2E (`pnpm e2e`). |
| Backoffice | not started | Phase C, branch `feat/auth-backoffice`. |

## Decisions

Agreed 2026-11-30:

- D1: Scope is AUTH-01..07 across API, client and backoffice — one plan, three phases and branches.
- D2: `sessions` table; access JWT `sub` = user public ID, `jti` = session public ID; middleware loads session + user each request. Refresh token is 32 random bytes stored as SHA-256, rotated on every refresh — instant revocation without trusting claims.
- D3: `users` holds auth columns only — phone, language and staff preset belong to their own features.
- D4: `role` and `status` are `text` with CHECK constraints; role is read from the DB, never from the JWT — claims can be stale.
- D5: Admin and test staff come from the `create-user` command; no demo seed — no known default passwords.
- D6: Auth.js runs the Google OAuth dance in the client, then `POST /api/v1/auth/google {idToken}`; the API verifies with `idtoken.Validate` (audience `GOOGLE_CLIENT_ID`).
- D7: Linking Google to an existing email needs `email_verified=true`, sets `password_hash = NULL`, revokes all sessions. Staff/Admin refused, inactive refused — prevents account takeover through an unverified email.
- D8: Reset mail goes through Mailpit (SMTP `:1025`, UI `:8025`) — no real mail in dev.
- D9: Reset link base follows the owner's role (customer → `CLIENT_URL`, admin/staff → `BACKOFFICE_URL`). Google-only accounts may use reset to set a first password.
- D10: Error envelope has stable codes plus `fields[]`; the API never localizes, frontends translate.
- D11: next-intl in both apps, `th` default and `en`, cookie `NEXT_LOCALE`, no locale in the URL. Auth strings only; the full switcher belongs to L10N.
- D12: Access TTL 24h, refresh 7 days sliding, absolute max 30 days; expiry goes to `/login?callbackUrl=` and back.
- D13: App-role enforcement is in the API; a role/app mismatch at login returns `INVALID_CREDENTIALS`, same as a wrong password — no role enumeration.
- D14: Backoffice `/` redirects by role; CASL role-only rules; two guard layers (`proxy.ts`, server layout). Client: home `/`, protected `/account`.
- D15: argon2id PHC passwords, 8–128 runes, no composition rules; a dummy hash verify runs for missing or passwordless users — timing equality.
- D16: No rate limiter (SEC-08 open). Reset mail is not re-sent if an unused token is under 60s old; the response is unchanged.
- D17: Tests are API unit (fakes) and integration (`bluebus_test`), frontend unit, Playwright per app. Google is tested manually.
- D18: After register: auto sign-in, then `callbackUrl` or `/`. After reset: `/login` with a notice.
- D19: No refresh-token reuse detection; a rotated-out token returns `REFRESH_TOKEN_INVALID`.
- D20: Branches `feat/auth-api`, `feat/auth-client`, `feat/auth-backoffice`, merged in that order; each app's E2E lives in its own branch.
- D21: API paths under `/api/v1/auth`; `/health` stays put.
- D22: Email trimmed and lowercased before storage and lookup; name trimmed, 1–100 chars.
- D23: Correct password on an inactive account returns `ACCOUNT_DISABLED`; the middleware answers 401 for inactive users.
- D24 (2026-12-02): Client auth pages live in the `(auth)` route group under `AuthShell` (split layout from `lg`: navy brand panel left, header actions and form right; mobile unchanged); home and `/account` sit in `(site)` with the plain `SiteHeader`. The root layout has no header, so a new page must go in one of the two groups.
- D24: Logout revokes only the current session.

Made during implementation:

- Login locks the user row (`SELECT … FOR UPDATE`) and re-checks the password hash before issuing a session — closes a race where a login could outlive Google-link or password-reset revoke-all.
- Reset, link and request take the user row lock first (order: users row → tokens/sessions) — avoids deadlocks. `ResetPassword` reads the token (`FindUsable`), locks the user, then `Consume` (atomic compare-and-set).
- `LinkGoogle` UPDATE guards `google_sub IS NULL AND role='customer' AND status='active'` — the check holds even if state changed after the read.
- Reset mail is sent asynchronously after commit (`context.WithoutCancel`, 15s timeout, ctx-aware SMTP dial) — keeps AUTH-05 response timing equal for existing and unknown emails, and a stuck SMTP server cannot hang requests.
- No `email` binding tag on request forms — gin would reject padded emails before the usecase normalizes them (D22). The usecase returns `INVALID_EMAIL`.
- Auth middleware answers 500, not 401, on DB errors — frontends must not sign users out on a blip.
- Register hashes the password outside the DB transaction — no connection held during argon2.
- Dependency pins to keep `go 1.25.0`: `golang.org/x/crypto` (v0.55 via api), `google.golang.org/api` v0.296.0, `golang.org/x/term` v0.45.0.
- Client: `src/features/auth/server.ts` is a second, server-safe barrel (no `"use client"` components) for `src/auth.ts`, `src/next-auth.d.ts` and `src/proxy.ts`. ESLint allows exactly `@/features/*/server` besides the main barrel — keeps the Auth.js route and proxy graph free of client code.
- Client: `proxy.ts` runs `auth()` on every page route on purpose. A refresh inside a server component cannot write the rotated cookie; in the proxy it can. The refresh single-flight (10 s reuse, one process only) lets the same-request render reuse the result.
- Client: a session with `error: "RefreshFailed"` counts as signed out everywhere (`isSignedIn`).
- Client: only a refused refresh ends the session — a 4xx response (401 `REFRESH_TOKEN_INVALID`, 403) sets `RefreshFailed`; a 5xx, 408, 429 or network error keeps the token so the next request retries (`nextToken`/`shouldEndSession` in the auth server barrel). Matches the API's "500 not 401 on a blip" rule.
- Client: a password reset while signed in signs the visitor out to `/login?reset=1`. The reset revokes every API session, but the cookie still looks signed in, so a plain redirect got bounced by the proxy to `/` with a dead session and no notice.
- Client: `safeCallbackUrl` returns the normalized path and rejects any that normalizes to `//…` (dot segments such as `/.//evil.com`, `/%2e//evil.com`).
- Client: form-error alerts carry `data-error-code`; E2E asserts the code, not just a visible error.
- Client E2E runs its own stack: API on `:8081` against `bluebus_e2e`, `next dev` on `:3100`, fixed test-only secrets (`e2e/env.ts`). It never touches the dev DB or the dev servers. Specs that change a password use their own account, so specs run in parallel.

## Open items / next steps

- [ ] SEC-08 rate limiting (login, register, reset request).
- [ ] Clean up old session and password-reset rows.
- [ ] Set gin trusted proxies before deploy; `ClientIP` is spoofable until then.
- [ ] An in-flight reset mail is lost on shutdown (async send).
- [ ] PROF-02 and STF-04/07 must call `SessionRepository.RevokeAllForUser`.
- [ ] L10N: language switcher and persistence.
- [ ] Phase C (backoffice), including its own E2E (same pattern as the client's).
- [ ] Client never validates the session with the API (no `/me` probe): a session revoked elsewhere (reset on another device, logout-all) looks signed in until the first API call returns 401.
- [ ] Transient refresh failures can still sign the user out. (1) Client axios path: the jwt callback keeps the expired access token, `getSession()` returns it, the retry gets 401 again and `endSession` runs. Do NOT fix this by skipping sign-out when the refreshed token equals the rejected one: that is also the shape of a session revoked elsewhere (reset on another device, logout-all; token not expired, `needsRefresh` false, API 401), where signing out is correct. A real fix needs a signal that tells the two apart, e.g. the access-token expiry or a "refresh pending" flag on the session (`accessTokenExpiresAt` is not exposed to the session today). (2) Server path, narrow race: the proxy's refresh gets a 5xx and keeps the cookie; the same request's server-component `auth()` retries (the single-flight does not cache rejections); if the API has recovered it rotates the refresh token, but an RSC cannot write cookies, so the next request presents the rotated-out token, gets 401 and signs out. Not a regression.
- [ ] Manual Google sign-in check on the client (D17), run by the user.

## Gotchas

- Banana-vendored files were edited: `internal/engine/response.go` (`FieldError`, `Fields`, `FailFields`, `SuccessStatus`) and `internal/engine/jwt.go` (`IssueSession`). Re-check them after `banana update`.
- `shared/response` `init()` registers a JSON tag-name func on gin's global validator.
- `idtoken.Validate` needs network access to Google's certs.
- gopls hides `integration`-tagged files unless `buildFlags` includes `-tags=integration`.
- `WriteError` hides the message for `AppError` status >= 500.
- ULID public IDs are predictable; never use them as secrets.
- The gorm logger (`infrastructure/database/gormlogger.go`) writes through zap with `ParameterizedQueries` and `IgnoreRecordNotFoundError`. Don't switch back to `gormlogger.Default`: it logs bound values (emails, argon2 hashes, reset token hashes) on every failed or slow query and on every not-found.
- Never log a mailer error's text: SMTP replies echo the recipient. `sendResetMailAsync` logs a reason class (`timeout`, `smtp reply 550`, ...).
- Google sign-in by an already linked `google_sub` issues the session without the user row lock, so a password reset committing in the same instant can miss that session. Narrow race on a passwordless path; accepted.
- `config.Load` refuses a `JWT_ACCESS_SECRET` under 32 bytes or equal to the `.env.example` placeholder, and an unparsable or non-positive TTL/cooldown. A fresh `.env` copied from `.env.example` will not boot until the secret is generated.
- Request bodies are capped at 1 MiB (`httpserver`); an oversized JSON body surfaces as 400 `BAD_REQUEST` from binding, not 413. Login skips the lookup for a password over 128 runes (dummy verify, `INVALID_CREDENTIALS`).
- The auth middleware also requires the token's `sub` to equal the session owner's public ID.
- Denied Google consent arrives as `/login?error=OAuthCallbackError` (Auth.js beta.31), not `AccessDenied`; `AccessDenied` only comes from a refusing `signIn` callback. The login page maps both to the "Google cancelled" notice.
- `next start` needs `AUTH_TRUST_HOST=true` (or `AUTH_URL`), otherwise Auth.js throws `UntrustedHost`; `next dev` does not. The E2E config sets both.
- Playwright starts its `webServer`s **before** `globalSetup`, and the API pings the DB on start, so the E2E API command creates and migrates `bluebus_e2e` itself (`task db:up db:e2e:create migrate:e2e && go run …`). `e2e/global-setup.ts` then truncates the auth tables, creates the seeded accounts with `create-user`, and deletes only Mailpit mail to `*e2e.bluebus.local` (developer mail stays).
- Reset mail is sent async, so `latestResetLink` polls Mailpit (`toPass`, 15 s). Two specs on one account inside 60 s would hit the reset-mail cooldown (D16) — another reason each reset spec has its own account.
- `next dev` does not pick up new keys in `messages/*.json` (loaded by a dynamic import in `src/i18n/request.ts`): restart it after adding keys, or it throws `MISSING_MESSAGE`.
- Next 16 allows one `next dev` per app directory, so stop `pnpm dev` in the client before `pnpm e2e`. Running `next dev` rewrites `next-env.d.ts` to the `.next/dev/types` paths; don't commit that change.

## Key files

- `apps/blue-bus-api/internal/usecase/auth.implem.go`
- `apps/blue-bus-api/shared/middlewares/auth.go`
- `apps/blue-bus-api/shared/response/error.go`
- `apps/blue-bus-api/internal/repository/{user,session,password_reset}.implem.go`
- `apps/blue-bus-api/internal/engine/jwt.go`
- `apps/blue-bus-client/src/auth.ts`, `src/proxy.ts`, `src/features/auth/`
- `apps/blue-bus-client/playwright.config.ts`, `e2e/`
