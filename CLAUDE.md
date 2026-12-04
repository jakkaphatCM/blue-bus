# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Blue Bus is a single-operator bus ticket booking web app (search → hold seats → book → simulated payment → e-ticket → staff QR check-in). It is a monorepo with three apps:

- `apps/blue-bus-api`: Go backend (cobra + fx + gin + gorm, Postgres)
- `apps/blue-bus-client`: customer (User role) frontend, port 3000
- `apps/blue-bus-backoffice`: Admin and Staff frontend, port 3001

Both frontends are Next.js 16 App Router apps scaffolded from the same deeploy-lab template (TypeScript, Auth.js v5, TanStack Query, axios, Tailwind v4, react-hook-form + zod) and share one architecture (see Frontend architecture). They are independent apps: no shared package, no imports between them. Next.js was chosen for the backoffice too because the API's JWT plugin only accepts `Authorization: Bearer`, which matches the Auth.js flow; the Vite template's httpOnly-cookie flow would need a second auth transport in Go. Each app accepts only its own roles at sign-in; the API still enforces role and ownership on every endpoint. Role-based permissions (CASL in `src/lib/casl/`, per `frontend-module/references/authz-decision.md`) belong in the backoffice only; the client has a single role.

`feature-list/` is the source of truth for scope and acceptance criteria. Read `feature-list/README.md` (roles, permission matrix, working assumptions such as the 10-minute seat hold, THB, Asia/Bangkok) and the relevant `feature-list/features/NN-*.md` before implementing a feature. `feature-list/cross-cutting/technical-features.md` lists the hard correctness requirements (TECH-01..19): race-free atomic seat holds, hold expiry judged by deadline rather than by cleanup jobs, idempotent payment callbacks, SSE seat updates, signed QR tokens, and server-side role/ownership checks.

### Feature progress

Before working on feature NN, read its spec `feature-list/features/NN-*.md` and, if it exists, its progress file `feature-list/progress/NN-*.md` (status per app, decisions and their reasons, open items, gotchas). At the end of a session that changed a feature, create or update its progress file from `feature-list/progress/_template.md`, bump its date, and record only what the code and git log don't show. Never edit the spec to track progress. A decision that other features must follow (e.g. the seat-locking strategy) goes into this CLAUDE.md, not a single feature's progress file.

## Commands

Root `Taskfile.yml` only pulls in the deeploy-lab agent-skills catalog tasks (`task skills:…`, `agents:…`, `rules:…`, `templates:…`).

The root is a pnpm workspace (`pnpm-workspace.yaml` → `apps/*`; the Go API has no `package.json` so it is not a member) with one `pnpm-lock.yaml`. Run `pnpm install` at the root, never inside an app. Root scripts: `pnpm dev:client`, `pnpm dev:backoffice`, and `pnpm test | typecheck | lint | build` (recursive across both frontends).

### API (`apps/blue-bus-api`, needs `.env` copied from `.env.example`)

```bash
task dev                          # task db:up (Postgres + Mailpit, waits until healthy), then go run ./cmd/app serve
task db:up / task db:down         # Postgres 17 and Mailpit (SMTP :1025, UI :8025)
task build                        # -> bin/blue-bus-api
task test                         # go test ./...
task test:integration             # needs Postgres; uses bluebus_test, build tag `integration`, -p 1
task user:create -- --role admin --email a@b.c --name Admin [--password-stdin]
task seed [-- --days 14]          # demo catalogue: stations, routes, buses, trips (idempotent; run task migrate:up first)
go test ./internal/engine -run TestCORS   # single package / single test
task migrate:new -- create_users  # golang-migrate pair in migrations/ (sequential numbering)
task migrate:up / task migrate:down
```

Server listens on `:8080`. The OpenAPI spec and Scalar UI are at `/api/docs` when `DOCS_ENABLED=true`. `GET /health` pings the DB. Reset mail lands in the Mailpit UI at `http://localhost:8025`. Catalogue demo data (stations, routes, buses, seats, trips) comes from `task seed`: idempotent, rolling window of today..today+N days, no users. Run `task migrate:up` first; on an unmigrated DB the seed fails with `relation "stations" does not exist`. Accounts still come from `task user:create` (e.g. `admin@bluebus.local`, `staff@bluebus.local`). `PAYMENT_CALLBACK_SECRET` is required, at least 32 bytes, and the `.env.example` placeholder is refused (same `openssl rand -base64 48`); `PAYMENT_CALLBACK_URL` (default `http://localhost:8080/api/v1/payments/callback`, the API calling itself), `PAYMENT_CALLBACK_DELAY` (default `2s`, `0s`-`30s`) and `PAYMENT_CALLBACK_POLL_INTERVAL` (default `1s`, `200ms`-`10s`) are optional. `JWT_ACCESS_SECRET` must be at least 32 bytes; the `.env.example` placeholder is refused, so generate one with `openssl rand -base64 64`. `.mcp.json` configures a Postgres MCP server against the local docker DB (`bluebus:bluebus@localhost:5432/bluebus`).

### Frontends (`apps/blue-bus-client`, `apps/blue-bus-backoffice`; pnpm only, `preinstall` rejects npm and yarn)

Same scripts in each app directory:

```bash
pnpm dev                          # client :3000, backoffice :3001
pnpm test                         # vitest run: client src/**/*.test.{ts,tsx} + messages/**/*.test.ts; backoffice src/**/*.test.{ts,tsx} + messages/**/*.test.ts
pnpm vitest run src/lib/format-currency.test.ts   # single file; add -t "name" for one test
pnpm typecheck                    # tsc --noEmit
pnpm lint                         # eslint (type-aware strict, jsx-a11y strict)
pnpm format
pnpm e2e                          # Playwright against the app's own E2E stack (see below)
```

`pnpm e2e` starts the app's own API and `next dev`, each against its own DB (created if missing, migrated, users deleted (cascading to sessions, reset tokens and holds) and test accounts seeded on each run; the client also runs `seed --days 2`): the client uses API `:8081`, `next dev` `:3100` and `bluebus_e2e`; the backoffice uses API `:8082`, `next dev` `:3101` and `bluebus_e2e_bo` (API tasks `db:e2e:create`/`migrate:e2e` take `E2E_DB=<name>`). Those ports must be free. Prerequisites: docker running (the API's compose Postgres and Mailpit), `task`, the `migrate` CLI, `go`, and `apps/blue-bus-api/.env`. Stop that app's `pnpm dev` first (Next 16 allows one `next dev` per app directory). Global setup's `DELETE FROM users` bypasses the "release seats in lock order before deleting users" rule; that is acceptable only because setup runs with no customer traffic. `next start` needs `AUTH_TRUST_HOST=true` (or `AUTH_URL`); `next dev` does not.

`.env.local` per app: `AUTH_SECRET` (use a different value in each app; the backoffice also keeps its session in its own cookie, `bluebus-bo.session-token`, because both apps share the `localhost` cookie jar) and `NEXT_PUBLIC_API_BASE_URL` (default `http://localhost:8080`). The API's `CORS_ALLOW_ORIGINS` must list both frontend origins (`http://localhost:3000,http://localhost:3001`).

## Git conventions (enforced by hooks)

Husky, commitlint and lint-staged live at the repo root (`.husky/`, `commitlint.config.js`, root `package.json`), so the hooks apply to **every** commit in the monorepo, including API-only changes. pre-commit runs root lint-staged, which picks up each frontend's own `lint-staged` config in its `package.json` (Go files are not linted by the hook). commit-msg runs commitlint with a custom pattern:

```
<type> : <module> :: <task>        e.g.  feat : booking :: add seat hold endpoint
```

Spaced single colon, then a double colon. Standard `type(scope): subject` is rejected. Lowercase subject, header ≤ 100 chars. Branches: `<type>/<module>-<short-task>` off `main`. See the `git-conventions` skill for MR description rules.

## Backend architecture

- **Wiring is centralized in `cmd/app/serve.go`.** Every constructor gets one `fx.Provide` line, and every route registrar gets one `fx.Invoke` line. Nothing self-registers. `httpserver.Start` must stay the last `fx.Invoke` so all routes exist before serving.
- `infrastructure/`: `config` (env + optional `.env`; `DB_USERNAME`, `DB_PASSWORD`, `DB_NAME` required), `database` (opens `*repo.DB`, pings on fx start), `httpserver` (builds the engine with recovery, zap request logging, CORS with credentials, docs).
- `internal/engine` and `internal/repo` are code vendored by the **banana CLI** (`banana.yaml` lists installed plugins: cors, docs, graceful, jwt, logger, pagination, postgres). We own the code and can edit it freely, but `banana update` may touch those files.
  - `engine` wraps gin. Handlers take `*engine.Context`, not `*gin.Context`. Respond through the envelope helpers `c.OK(engine.Data{Kind/Item/Items/Pagination…})` and `c.Fail(status, engine.ErrXxx, msg)`, never raw `c.JSON`.
  - OpenAPI is generated from code: chain `.Doc(engine.Summary(..), engine.Tags(..), engine.In[T](), engine.Out[T](status))` on a route. Only routes with `.Doc` appear in the spec. This replaces the swaggo annotations described in the `backend-module` skill.
  - `repo` wraps gorm. `repo.New[T](db)` gives a generic context-aware CRUD `Repository[T]`. Transactions travel in the context: any repo call made with the ctx from `db.InTx(ctx, fn)` joins that transaction. Seat hold, booking, payment and cancellation atomicity (TECH-03..09) should be built on this. A lock-free read spanning several statements that must show one moment (a booking with its payments and tickets) runs in `db.InReadSnapshot(ctx, fn)` (read-only REPEATABLE READ, also on `TxRunner`), like `GetBooking` and `CurrentBooking`; reordering the reads only produces a different mix.
  - Don't set `TimeZone` in the DSN (the URL encoding breaks the pgx driver). Use `timestamptz` columns.
- Feature layering (from the `backend-module` skill, which only `health` currently exercises): `routers/{feature}.router.go` → `internal/handler/{feature}.handler.go` → `internal/usecase` (interface + `.implem.go`) → `internal/repository` (interface + `.implem.go`) → `models/`. Request/response DTOs go in `internal/domain/{requestForm,responseForm}` and are imported only by routers and handlers. Health is a deliberate exception: it calls the DB directly with no usecase.
- Schema is migration-driven (golang-migrate in `migrations/`, no `AutoMigrate`). GORM models mirror the migrations. Entities get an internal auto-increment PK plus a public ULID (see `backend-module/references/id-decision.md`).
- Money is `numeric(10,2)` in the DB, `decimal.Decimal` in Go (never `float64`) and a JSON **string** on the wire (`"650.00"`, use `StringFixed(2)`: `decimal.String()` drops trailing zeros). Computed only by the API.
- **Station names** do not repeat the city ("หมอชิต 2"; the province says it), and several provinces share one ("บขส. 2"): a station is unique by (province, name), and the API returns `province` with every station, including trip origin and destination. Frontends never show a bare station name outside the search form; the client uses `stationLabel` (`src/lib/station-name.ts`, "กรุงเทพมหานคร (หมอชิต 2)").
- Seat identity is the trip's public ID plus `seat_no` (`1A`…`15D`); seats have no ULID. A trip's seat map is its `trip_seats` rows, copied from the bus's `bus_seats` (layout from the `seatlayout` template) when the trip is created.
- **Bookable** (`scheduled` AND `booking_open` AND `departure_at > now + 15m`) is written once as `repository.BookableTrips(now)`; online booking closes 15 minutes before departure (`repository.BookingCutoff`, equal to the 15m `SEAT_HOLD_TTL` cap, so a hold never outlives departure). Search, trip details and seat holds must reuse it, never re-implement it. Booking confirm and payment use `repository.OpenForBooking` (`scheduled` AND `booking_open`, no cutoff; B5: the cutoff gates starting a hold, not confirming it) instead, because a hold granted before the cutoff ends at least 5 minutes before departure. The scope qualifies its columns with `trips.`, so it is safe in queries joined with routes, stations or buses, but those queries must not alias the trips table.
- **Seat state:** a seat's state is a `trip_seats` row. "Held" is derived (`hold_id` set and `held_until > now`), never stored. `repository.SeatStateSQL` and `models.TripSeat.StateAt` are the only two definitions and must agree (`held_until == now` is available).
- **Seat lock order:** every seat-changing transaction locks the `users` row, then the `holds` row(s), then the `bookings` row (when the transaction touches one), then the `payments` row (payment confirmation), then the `trip_seats` rows in one `SELECT … FOR UPDATE ORDER BY trip_id, bus_seat_id`, including every seat it will release. Booking, payment, cancellation and admin block must follow it. Order: users → holds → bookings → payments → trip_seats. `CreateBooking` locks users → hold → `LockByHold` and inserts the `bookings` row; it runs the `IsOpenForBooking` check after `LockByHold`, under the seat lock, and payment must do the same. `CreateHold` replacing a pending booking locks users → holds (the active hold, or the pending booking's `converted` hold) → the booking (`FindByIDForUpdate`) → seats. Trips are not in the order: `CreateHold` checks bookability before it locks seats, so a future trip cancel or close-booking feature must lock and update that trip's `trip_seats` rows in the same order, or `CreateHold` must re-check `IsBookable` after `LockForHold`; otherwise a hold can slip in. Anything that deletes holds or users must first lock and release the hold's seats in lock order (`LockByHold` + `ReleaseByHold`), because the `ON DELETE SET NULL` cascade updates `trip_seats` in arbitrary order and can deadlock with a concurrent `CreateHold`.
- **Booking status:** the shown status is `models.Booking.StatusAt(now)` (`expires_at == now` reads expired); `BookingRepository` SQL that filters by status uses `expires_at <= now` / `> now` and must agree with it.
- **Booking seats and replacement:** a booking's seats stay held by its `converted` hold until payment (the hold stays `converted` even when the booking expires). A new hold cancels a pending booking only when the request carries `replaceBookingId` (B6: cancelling a pending booking needs the user's consent); the id is ignored when there is no live pending booking. P4: a live pending booking that has a pending payment attempt is not replaced even with `replaceBookingId`; `POST /holds` answers `PAYMENT_IN_PROGRESS` (`pendingToReplace` in `hold.implem.go`). One past its deadline is replaced without consent, payment attempt or not. Per user there is at most one active hold or one pending booking, kept under the `users` row lock, so the `bookings_one_pending_per_user` partial unique index never fires.
- **Payments** (simulated, feature 11): a `payments` row is an attempt and doubles as the callback outbox (`callback_due_at`, `callback_next_at`, `callback_attempts`, `callback_delivered_at`); the attempt carries its pre-decided `outcome`. `CreatePayment` never confirms anything. `POST /api/v1/payments/callback` (`HandleCallback`) is the only path that confirms a booking; it is verified by `shared/utils/paysig` (HMAC-SHA256 of `timestamp.rawBody` with `PAYMENT_CALLBACK_SECRET`, headers `X-Payment-Timestamp` / `X-Payment-Signature`, 5 minute tolerance), and a bad signature is `INVALID_SIGNATURE` 401. The worker (`internal/worker/payment_callbacks.go`, every `PAYMENT_CALLBACK_POLL_INTERVAL`) claims up to 20 due rows with `FOR UPDATE SKIP LOCKED` under a 30s lease, POSTs with a 5s timeout and no transaction open, marks the row delivered on a 2xx, and stops re-claiming a row after 10 attempts (logged at error). A success callback takes the seat lock order, reads `now` **after** the locks and judges the deadline there (`expires_at <= now` is expired), never by whether the sweeper ran. If the booking is past its deadline it is expired through `expireLockedBooking` (`booking_expire.go`, shared with the sweeper's booking pass); a success that cannot confirm (booking expired or cancelled, trip closed to booking, seats no longer held by the hold) ends the attempt `refund_required` and leaves the booking and any new hold as they are. Replays and parallel duplicates are idempotent: a non-pending attempt returns its status. Confirming runs `BookByHold`, which sets the seats `booked` and drops their `hold_id`, so a booked seat is linked to its booking by `booking_items`, not by the hold.
- **Identity numbers** on a booking are returned as `idLast4` only and are never logged.
- **Seat events:** the `trip_seats` trigger bumps `version` and calls `pg_notify('trip_seat_changes', …)` on every status or hold change. Never publish seat events from Go.
- **Realtime** (`infrastructure/realtime`): one `LISTEN trip_seat_changes` connection per instance feeds an in-process `realtime.Broker` keyed by trip public ID; `GET /api/v1/trips/{tripId}/seats/stream` is public (EventSource cannot send Bearer) and answers `ready` / `seat` / `resync` plus `: ping`. Publish never blocks: a full subscriber queue is dropped and replaced by one `resync`. After every successful `LISTEN` (the first included) all subscribers get `resync`. Go's TCP keepalive (~2.5 min) is what bounds a half-open LISTEN connection.
- **Long-lived handlers** (SSE) must not clear the write deadline: they extend a rolling per-frame deadline (`frameWriteWindow`, 10s) so the server `WriteTimeout` stays for normal requests and a stalled reader cannot block forever. They return on `Engine.Draining()` so shutdown does not wait out its 5s timeout.
- **Hold sweeper** (`internal/worker`, `SEAT_HOLD_SWEEP_INTERVAL`, default 2s to meet TECH-01, 1s-1m): each tick runs two passes in batches of 100. The hold pass expires `active AND expires_at <= now` holds, one transaction per hold, in the seat lock order (users → hold → `LockByHold` → `ReleaseByHold`). The booking pass then expires due pending bookings, one transaction per booking (users → hold → booking → `LockByHold` → `ReleaseByHold`, status `expired`), skipping one that is no longer pending. It is status hygiene plus the release broadcast (TECH-08); correctness never depends on it. A failing hold or booking is logged and skipped. Expiry by deadline is silent until a sweep, so the broadcast lags up to the interval.
- **Trip creation** must go through `TripRepository.Create`, which materializes the trip's `trip_seats` in the same transaction.
- `trips_bus_no_overlap` (exclusion constraint, no overlapping non-cancelled trips per bus) needs the `btree_gist` extension, created by migration 000008.
- Time zone is Asia/Bangkok through `clock.Bangkok` / `clock.DayNumber` (`shared/utils/clock`), never `time.Local`.
- **Server config coupled to client constants:** `EXPIRED_HOLD_GRACE_MS` (15s, own-seat grace before refetch, for a held seat and for a pending booking's seats alike: the same sweeper loop expires both) assumes `SEAT_HOLD_SWEEP_INTERVAL` ≤ ~10s. The countdown progress fallback (`600_000`), the "10 minutes" copy and the E2E `/^(09|10):\d\d$/` regex assume `SEAT_HOLD_TTL` = 10m. `PAYMENT_CALLBACK_URL` names the API's own port: each E2E stack (API `:8081` / `:8082`) must set it to its own `/api/v1/payments/callback`, or the default `:8080` callback never reaches it. The client's `LATE_RESULT_WINDOW_MS` (30s, how long the booking page polls after the deadline for a late callback) assumes `PAYMENT_CALLBACK_DELAY` + `PAYMENT_CALLBACK_POLL_INTERVAL` stays under it (defaults 2s + 1s; the allowed maximum 30s + 10s would outlast it). Change those env values and these together.

### Auth and sessions (all features follow this)

- The access JWT `jti` is the session public ID and `sub` is the user public ID. `sessions` rows are the source of truth. Refresh tokens are random, stored as SHA-256 and rotated on every refresh.
- Protect routes with `Authenticator.Require()`, then `middlewares.RequireRoles(...)`. Read the caller with `middlewares.PrincipalFrom(c)`.
- Never trust a role claim. The middleware loads session and user from the DB on every request, so role and status are always current. A DB error answers 500, not 401, so frontends do not sign users out on a blip.
- Usecases return `apperror` values. Handlers write them with `response.WriteError`, which emits stable codes plus `fields[]`. The API never localizes. Frontends translate codes.
- Anything that deactivates a user or changes their credentials must call `SessionRepository.RevokeAllForUser`.
- Lock order is the `users` row first, then tokens and sessions.
- ULID public IDs are predictable. Never use them as secrets.

## Frontend architecture

Applies identically to both `apps/blue-bus-client` and `apps/blue-bus-backoffice`.

- Feature-folder layout per the `frontend-module` skill: `src/app/` is the routing layer (thin route files that compose features; **never** create `src/pages/`), `src/features/{x}/` holds `api/ components/ hooks/ types/ utils/ store/` behind an `index.ts` barrel, and ESLint blocks cross-feature imports and deep imports. Shared code goes in `components/` (cva), `lib/`, `types/`.
- A feature may add a second entry point, `src/features/{x}/server.ts`: a server-safe barrel (types, transport, pure helpers, no `"use client"` components) for modules that `src/auth.ts`, `src/proxy.ts` and `src/next-auth.d.ts` import, so the Auth.js route and the proxy never pull client components into their graph. `index.ts` re-exports it (`export * from "./server"`). ESLint allows exactly `@/features/*/server` besides the main barrel; every other deep import stays blocked. The client's `auth` feature uses it; both apps use it.
- Named exports only. Default exports are allowed solely in Next framework files (`page.tsx`, `layout.tsx`, `next.config.ts`, etc.).
- `src/service/api.ts` holds the axios singleton, the only path to the network. Feature data calls plus their TanStack Query hooks live in that feature's `api/`.
- `EventSource` is the one other network path and is opened only through `src/service/event-stream.ts`. Seat state merges by per-seat `version` (a strictly newer live version beats a snapshot; on a tie the snapshot wins). Every `ready`/`resync` reloads the snapshot, including during the first fetch: cancel the in-flight fetch, invalidate, and buffer events seen while the cache is empty, applying them after the fetch lands. Fetch first, then merge (never read the cache before the `await`).
- Auth flow: `src/auth.ts` (Auth.js, JWT strategy) stores the backend access token on the session. `AccessTokenSync` in `app/providers.tsx` copies it into an in-memory store (`service/token-store.ts`) during render. The axios request interceptor reads it on the client, or calls `auth()` on the server. On a 401 the client does one single-flight session refresh and retries once, then signs out to `/login`. In both apps credentials `authorize()` calls the API login (the backoffice sends `app: "backoffice"`, so customer accounts are refused there), the `jwt` callback refreshes, a 4xx refresh response ends the session, and a 5xx/network error keeps the token (a transient failure can still end it through the client's retry-401 path or a narrow server race, see the auth progress file). The backoffice routes `/` by role to `/admin` or `/staff`; both area layouts re-check the role on the server.
- **Client sizes are rem-based** (`apps/blue-bus-client`): `html` font-size is `clamp(100%, 0.8333vw, 137.5%)`, so the whole UI scales like a browser zoom above 1920px wide. Write sizes as tokens, spacing units or rem (arbitrary values as `[1.0625rem]`, icons as `size-*` classes, never `width="20"`), not px. Only hairlines, shadows and px breakpoints (`min-[390px]:`) stay px. Breakpoints don't move: rem in media queries uses the initial font size.
- **Custom theme tokens and `cn()`:** every custom `@theme` token in `src/app/globals.css` (font sizes, radius, spacing, container, shadow, animate) must also be listed in the `extendTailwindMerge` config in `src/lib/utils.ts`. Otherwise tailwind-merge reads an unknown `text-*`/`shadow-*` value as a colour and `cn()` drops it when a colour class follows.
- The `frontend-testing` and `frontend-review` skills define test conventions and pre-merge review.
