# 01 — Authentication

Spec: [features/01-authentication.md](../features/01-authentication.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | AUTH-01..07 endpoints under `/api/v1/auth`, session middleware, role guard, `create-user` command. |
| Client | done (manual Google check pending — run by user) | Login, register, forgot/reset, `/account`, header user menu, Google via Auth.js, `proxy.ts` guard; unit tests plus Playwright E2E (`pnpm e2e`). |
| Backoffice | done | Login, forgot/reset, role home `/admin` and `/staff`, `/` redirects by role, CASL nav, `proxy.ts` plus server-layout guards; unit tests plus Playwright E2E (`pnpm e2e`). |

### Acceptance (spec rows)

- [x] AUTH-01 — client only (Customer role). API + client E2E.
- [x] AUTH-02 — generic error, deactivated refused (`ACCOUNT_DISABLED`), role landing. Client + backoffice E2E.
- [x] AUTH-03 — API session revoked on logout, protected pages go to `/login?callbackUrl=`. Client + backoffice E2E.
- [ ] AUTH-04 — done in API + client (Staff/Admin refused by the API) except the manual Google check, pending (user, D17; the same task as the manual Google check below).
- [x] AUTH-05 — identical response, single-use 30-min link, sessions end; staff link points at the backoffice. API integration + both E2E suites.
- [x] AUTH-06 — API `RequireRoles`; backoffice proxy + area layouts redirect the wrong role; nav lists only permitted modules. Backoffice E2E.
- [x] AUTH-07 — refresh in the Auth.js `jwt` callback (both apps), expiry to `/login?callbackUrl=` and back. Unit tests; client E2E covers the callback return.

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
- D11: next-intl in both apps, `th` default and `en`, cookie `NEXT_LOCALE` in the client, but the backoffice uses its own `bluebus-bo.locale` (feature 02: both apps share the `localhost` cookie jar and the account's language now drives the cookie), no locale in the URL. Auth strings only; the full switcher belongs to L10N.
- D12: Access TTL 24h, refresh 7 days sliding, absolute max 30 days; expiry goes to `/login?callbackUrl=` and back.
- D13: App-role enforcement is in the API; a role/app mismatch at login returns `INVALID_CREDENTIALS`, same as a wrong password — no role enumeration.
- D14: Backoffice `/` redirects by role; CASL role-only rules; two guard layers (`proxy.ts`, server layout). Client: home `/`, protected `/account`.
- D15: argon2id PHC passwords, 8–128 runes, no composition rules; a dummy hash verify runs for missing or passwordless users — timing equality.
- D16: Reset requests are rate limited per email (SEC-08, 2026-12-10, see CLAUDE.md "Rate limiting"). Reset mail is not re-sent if an unused token is under 60s old; the response is unchanged.
- D17: Tests are API unit (fakes) and integration (`bluebus_test`), frontend unit, Playwright per app. Google is tested manually.
- D18: After register: auto sign-in, then `callbackUrl` or `/`. After reset: `/login` with a notice.
- D19: No refresh-token reuse detection; a rotated-out token returns `REFRESH_TOKEN_INVALID`. **Superseded 2026-12-16 (feature 27):** a previous token presented more than `RefreshReuseGrace` (1 min) after its rotation now revokes its session; see CLAUDE.md "Auth and sessions".
- D20: Branches `feat/auth-api`, `feat/auth-client`, `feat/auth-backoffice`, merged in that order; each app's E2E lives in its own branch.
- D21: API paths under `/api/v1/auth`; `/health` stays put.
- D22: Email trimmed and lowercased before storage and lookup; name trimmed, 1–100 chars.
- D23: Correct password on an inactive account returns `ACCOUNT_DISABLED`; the middleware answers 401 for inactive users.
- D25 (2026-12-02): Client auth pages live in the `(auth)` route group under `AuthShell` (split layout from `lg`: navy brand panel left, header actions and form right; mobile unchanged); home and `/account` sit in `(site)` with the plain `SiteHeader`. The root layout has no header, so a new page must go in one of the two groups.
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
- Both apps (2026-12-10): `refreshPending` is set by the server only (never decided by the browser clock), only for an expired token, and the 401 handler never compares the refreshed token with the rejected one (a revoked session looks exactly like that). A refused retry still signs out, flag or not.
- Client: only a refused refresh ends the session — a 4xx response (401 `REFRESH_TOKEN_INVALID`, 403) sets `RefreshFailed`; a 5xx, 408, 429 or network error keeps the token so the next request retries (`nextToken`/`shouldEndSession` in the auth server barrel). Matches the API's "500 not 401 on a blip" rule.
- Client: a password reset while signed in signs the visitor out to `/login?reset=1`. The reset revokes every API session, but the cookie still looks signed in, so a plain redirect got bounced by the proxy to `/` with a dead session and no notice.
- Client: `safeCallbackUrl` returns the normalized path and rejects any that normalizes to `//…` (dot segments such as `/.//evil.com`, `/%2e//evil.com`).
- Client: form-error alerts carry `data-error-code`; E2E asserts the code, not just a visible error.
- Client E2E runs its own stack: API on `:8081` against `bluebus_e2e`, `next dev` on `:3100`, fixed test-only secrets (`e2e/env.ts`). It never touches the dev DB or the dev servers. Specs that change a password use their own account, so specs run in parallel.

Phase C (backoffice), 2026-12-02:

- Route layout: `(auth)` group (`/login`, `/forgot-password`, `/reset-password`) under `AuthShell` (navy brand panel from `lg`, mockup BoLogin). `/admin` and `/staff` are plain segments whose layouts check the CASL area subject on the server and wrap `AppShell` (mockups BoAdmin/BoStaff: 248px white sidebar, 64px header with role badge, name, logout; below `lg` the sidebar stacks above the header). `/` has no page of its own and redirects by role. A new module page goes under its role's segment so it inherits the guard and shell. Layout and page render in parallel, so a page must not rely on the layout redirect for anything privileged (API data is safe: the API answers 403).
- Nav lists only modules whose page exists: `NAV_ITEMS` entries keep `href: null` until the module ships, so today each role sees only Home. Set the `href` when building the module; the CASL rule already decides who sees it.
- A customer signing in to the backoffice gets `INVALID_CREDENTIALS` (the login sends `app: "backoffice"`, D13); a deactivated staff/admin gets `ACCOUNT_DISABLED`.
- Backoffice E2E runs its own stack: API on `:8082` with `BACKOFFICE_URL=http://localhost:3101` (so staff reset links open the E2E backoffice), `next dev` on `:3101`, database `bluebus_e2e_bo`. Its own DB (not `bluebus_e2e`) because both suites truncate the auth tables in global setup; the API tasks `db:e2e:create`/`migrate:e2e` take `E2E_DB=<name>` (default `bluebus_e2e`). Accounts use `*@e2e-bo.bluebus.local`, chosen so neither suite's Mailpit cleanup query (`to:"e2e.bluebus.local"` vs `to:"e2e-bo.bluebus.local"`) matches the other's mail. The inactive staff account is created with `create-user`, then set `status='inactive'` with SQL in global setup.

## Open items / next steps

- [x] SEC-08 rate limiting (PR #36): login 5 failures per email in 15 min, reset requests 5 per email per hour, keyed by the normalized email as typed (unknown emails alike, so a 429 reveals no account). Per email, not per IP, because login reaches the API from the Next server's IP. Both apps show `errors.RATE_LIMITED`. Register and Google sign-in are not limited (not in the spec).
- [ ] SEC-08 follow-ups (minor, from the final review):
  - Done (PR #37): a completed password reset clears the login block (`loginLimit.Reset` after the commit), because it proves access to the mailbox, so the new password signs in at once.
  - One login key serves both apps, and a correct password in the wrong app counts as a failure (D13), so five tries in the wrong app lock the right one for 15 minutes.
  - **Decided (2026-12-10):** a targeted lockout of a known staff or admin email stays possible; the current rule (a blocked email is refused, even with the right password) stays until deploy. Then key the login and reset limits on (email, client IP), together with the trusted-proxies work and the Next server forwarding the client IP. Rejected: letting a correct password through while still counting it (verifying every attempt even while blocked gives an attacker unlimited guesses) and a growing delay (holds requests open, costs the server, still slows the real user). Device cookies (OWASP) were the bigger alternative the user did not choose.
- [ ] Per-IP rate limits (SEC-08 follow-up) need `TRUSTED_PROXIES` set for the deploy and the Next server forwarding the client IP; the in-memory limiter is per process.
- [ ] Clean up old session and password-reset rows.
- [x] Gin trusted proxies are set from `TRUSTED_PROXIES` (2026-12-16; empty by default, so `ClientIP` is the TCP peer and `X-Forwarded-For` is ignored). A deploy behind a proxy must list it.
- [ ] An in-flight reset mail is lost on shutdown (async send).
- [x] PROF-02 (feature 02, 2026-12-15): a password change calls `RevokeAllForUserExcept` (the calling session stays) plus `InvalidateUnused`, not `RevokeAllForUser`; D3 is fulfilled by `users.phone` / `users.language` (migration 000025). (STF-04/07 use `RevokeAllForUser`, PR #38.) The API middleware already refuses inactive users on the next request, but a deactivated or demoted staff member keeps the backoffice shell until the next token refresh or the first API call that returns 401/403; the API still enforces everything.
- [x] L10N: language switcher and persistence (feature 28: `LanguageSwitcher` in both apps; sign-in applies the account language). Verified 2026-12-17.
- [x] Accepted (2026-12-17): neither app validates the session with the API (no `/me` probe): a session revoked elsewhere (reset on another device, logout-all) looks signed in until the first API call returns 401. Role and status can now change inside the app (feature 22, PR #38): a deactivated or password-reset staff member's backoffice shell stays visible until the first API call. That call gets 401, the refresh is refused because the session was revoked, and the user is signed out; pages fetch on load, so this is quick (the staff-accounts E2E sees `/login` on the next navigation after a reset). In the backoffice, role and ability still come from the JWT copy of `user`, which only updates on refresh (up to 24 h), so a role change (none exists in the UI yet) would lag the same way.
- [x] Backoffice `AppNav`: an area home matches only itself and a module owns its sub-pages (`isActiveNavItem`, `components/nav/nav-items.ts`). Verified 2026-12-17.
- [x] Transient refresh failures no longer sign the user out (both apps, PR #35).
  - (1) Browser path: `nextToken` marks the JWT `refreshPending: true` when a refresh fails transiently **and** the access token has expired (`accessTokenExpired`, no leeway). The session callback copies it to the browser, and the axios 401 handler (`unauthorizedAction`) then fails that request instead of signing out; the next request refreshes again. A session revoked elsewhere still has a valid token, is never marked, and signs out on the refused retry.
  - (2) Server path: the refresh single-flight reuses a transient rejection for 5 s (`REFRESH_FAILURE_REUSE_MS`), so a server component's `auth()` in the same request no longer rotates the refresh token where it cannot write the cookie.
  - A request failed this way carries no response (`pendingRefreshError`), so it reads "ระบบขัดข้อง ลองใหม่อีกครั้ง" instead of "เข้าสู่ระบบก่อน" (the user is still signed in; `/login` would bounce them back).
  - Still open (minor, from the final review):
    - The single-flight is per process, so with several instances two requests of one session can still race (see the LIMITATION comment in `src/auth.ts`).
    - Clock skew: if the Next server's clock is behind the API's, the API can refuse a token that Next still counts as inside the 60 s leeway. A transient refresh failure then sets no flag and the user signs out. Fix if seen: flag on any transient failure of an attempted refresh (`needsRefresh`).
    - The 5 s server-path window assumes render-time `auth()` runs right after the proxy. A future page with slow server-side API calls could refresh later and rotate the token where it cannot write the cookie.
    - No test covers the wiring itself (the session callback copying `refreshPending`, the interceptor feeding `unauthorizedAction`); only the pure functions are tested.
    - `getSession()` returns `null` on any fetch failure of `/api/auth/session` (Next restarting, network lost between the 401 and the session call), and that still signs the user out. This predates the change and is outside "API blip".
- [ ] Manual Google sign-in check on the client (D17), run by the user.

## Gotchas

- 2026-12-10 (PR #32): on a full page load every ungated client query (My Bookings, a booking, an order) went out once with no `Authorization`, got 401 and succeeded on the refresh-retry. `SessionProvider` had no initial session, so `useSession()` was still loading when the first queries fired (the hold/order queries waited for `useSignedIn`, so `/` never showed it). Both root layouts now pass `auth()`'s session to `Providers`. next-auth reads that prop only on mount; login (`signIn(..., { redirect: false })`) and the other tabs still update the session through their own events, and logout and Google sign-in reload the page.
- Backoffice I1 (2026-12-02): both apps ran on localhost with the default `authjs.session-token` cookie (cookies ignore ports) and a shared local `AUTH_SECRET`, so a customer session opened on :3001 decoded fine and looped `/` -> `/staff` -> `/`. Fixed twice: (a) `isBackofficeSession` (signed in AND runtime role admin/staff) gates the proxy (`proxyDecision`), `/`, the area layouts and `getServerAbility`; a foreign-role session counts as signed out; (b) the backoffice uses its own cookie `bluebus-bo.session-token` (`__Secure-` prefix over https). Use a different `AUTH_SECRET` per app.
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
- Playwright starts its `webServer`s **before** `globalSetup`, and the API pings the DB on start, so each app's E2E API command creates and migrates its DB itself (client: `task db:up db:e2e:create migrate:e2e && go run …` on `bluebus_e2e`; backoffice: the same with `E2E_DB=bluebus_e2e_bo`). Each `e2e/global-setup.ts` then truncates the auth tables, creates the seeded accounts with `create-user`, and deletes only its own Mailpit mail (client `*e2e.bluebus.local`, backoffice `*e2e-bo.bluebus.local`; developer mail stays). The backoffice setup also sets the inactive staff account's `status` with SQL.
- Reset mail is sent async, so `latestResetLink` polls Mailpit (`toPass`, 15 s). Two specs on one account inside 60 s would hit the reset-mail cooldown (D16) — another reason each reset spec has its own account.
- `next dev` does not pick up new keys in `messages/*.json` (loaded by a dynamic import in `src/i18n/request.ts`): restart it after adding keys, or it throws `MISSING_MESSAGE`.
- Next 16 allows one `next dev` per app directory, so stop that app's `pnpm dev` before its `pnpm e2e` (client `:3000`, backoffice `:3001`). The two suites use different ports, databases and mail domains, so they should be able to run side by side (not tried yet). Running `next dev` rewrites `next-env.d.ts` to the `.next/dev/types` paths; don't commit that change.

## Key files

- `apps/blue-bus-api/internal/usecase/auth.implem.go`
- `apps/blue-bus-api/shared/middlewares/auth.go`
- `apps/blue-bus-api/shared/response/error.go`
- `apps/blue-bus-api/internal/repository/{user,session,password_reset}.implem.go`
- `apps/blue-bus-api/internal/engine/jwt.go`
- `apps/blue-bus-client/src/auth.ts`, `src/proxy.ts`, `src/features/auth/`
- `apps/blue-bus-client/playwright.config.ts`, `e2e/`
- `apps/blue-bus-backoffice/src/auth.ts`, `src/proxy.ts`, `src/features/auth/`, `src/lib/casl/`, `src/components/{app-shell.tsx,nav/}`, `src/app/{admin,staff}/layout.tsx`
- `apps/blue-bus-backoffice/playwright.config.ts`, `e2e/`
