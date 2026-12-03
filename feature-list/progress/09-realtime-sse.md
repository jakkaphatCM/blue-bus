# 09 — Realtime seat updates (SSE)

Spec: [features/09-realtime-sse.md](../features/09-realtime-sse.md)
Last updated: 2026-12-03

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done on `feat/seat-realtime` (SSE-01, 02, 04, 05) | Listener, broker, stream endpoint, sweeper. Expiry broadcast is up to the sweep interval (default 10s), not TECH-01's 2s; see Open items. |
| Client | done (SSE-03, 04) on `feat/seat-realtime` | `src/service/event-stream.ts`, live seat map, conflict notice, reconnecting/degraded banners. |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H10): `BEFORE UPDATE` bumps `trip_seats.version`; `AFTER UPDATE`, when `status` or `hold_id` changed, calls `pg_notify` on channel `trip_seat_changes` with `{"tripId","seatNo","status","version"}` (`status` is `held` when available with a `hold_id`). Writers emit events without application code, so Go never publishes seat events.
- 2026-12-02 (H1): PR2 (`feat/seat-realtime`) adds the SSE stream, an in-process broker, the `LISTEN` listener and the expiry sweeper.

- 2026-12-03 (H11, H12, H15–H24): H11 client flow and H12 light E2E (one spec, two tests: rival hold seen within 2s; hold → countdown → cancel). H15–H24 (stream contract, broker/listener, long-lived responses, sweeper, client stream, sign-in before hold, mockup gaps, code placement, pure-logic tests, "mine") were proposed in the plan, built as written except for the rulings below, and **still need the user's sign-off** (executed on "read and execute the plan"). Decision text lives in the plan, not here; the durable rules are in CLAUDE.md.
- 2026-12-03: passenger count moved to seat selection (user decision); H11 pax param dropped. H11 now reads `/trips?from=&to=&date=` → `/trips/[tripId]/seats` (no `pax`), and H20's callback is `/trips/{id}/seats?seats=…` capped at 6. E2E: `openSeatMap` no longer sets a passenger count; test (a) the watcher picks 1A and the rival 1A+1B, test (b) the customer picks 2A+2B.
- 2026-12-03 (ruling): the sweeper and client constants are coupled to server config; `SEAT_HOLD_SWEEP_INTERVAL` default stays 10s pending the user's call (a 2s default is a one-line change).
- 2026-12-03 (ruling, rolling write deadline): the plan's "clear the write deadline once" lets a stalled reader block forever and defeats fast shutdown. Each frame now extends a 10s deadline (`frameWriteWindow`); the stream still outlives the server `WriteTimeout`.
- 2026-12-03 (ruling, resync on every LISTEN): resync goes to all subscribers after every successful connect including the first (closes the startup gap; with zero subscribers it is harmless).
- 2026-12-03 (ruling, fetch-then-merge): the plan's `queryFn` read the cache before awaiting and dropped live events during the fetch. It now fetches, then merges. `mergeSnapshot` on an equal version lets the snapshot win (deadline-based state the trigger never announces); only a strictly newer live version is kept.
- 2026-12-03 (ruling, first-fetch cancel + buffer): `ready`'s invalidate was absorbed by the in-flight first fetch and events arriving with an empty cache were dropped. With no data the client cancels the fetch, invalidates, and buffers early events, applying them version-guarded after the fetch lands.
- 2026-12-03 (ruling, own-seat grace): see 07 (15s grace + refetch). E2E role swap: in test (a) the rival holds and the customer watches, so parallel test (b) cannot release the watcher's hold; H12(a) semantics are unchanged. Other rulings: 08 (hold page) and 03 (date keys).

## Open items / next steps

- [ ] User sign-off on H15–H24 and the 10s sweep default (expiry latency ≤10s vs TECH-01's 2s).
- [ ] Pending: screenshots (390px/1280px), dev check with two browsers (needs the user's API restarted), PR body; backoffice E2E was not run (same one-line global-setup change).
- [ ] Deferred minors, API: `Heartbeat <= 0` panics (`time.NewTicker`); the per-connect existence check uses the heavy `FindSummaryByPublicID`; `Out[any](200)` documents JSON for an SSE response; no test for a stalled reader or the handler's Draining branch; no liveness check on the LISTEN connection; no fxtest for `RunListener`; the sweeper does not reach later holds if 100+ persistently failing holds sit at the head of the order (status/broadcast only).
- [ ] Deferred minors, client: cancelled first fetch is not aborted (no `AbortSignal`); pending buffer is cleared on the next event, not when data lands; E2E contexts close only on the success path and do not wait for SSE `ready` before the rival holds.
- [ ] No per-client stream cap (deploy concern; add at the proxy or a limiter).

## Gotchas

- Expiry by deadline changes no row, so it emits no NOTIFY: a seat becoming available because `held_until` passed is silent until the sweeper clears it or the client re-fetches. The client must also expire held seats by deadline locally.
- Deleting a hold or a user (CASCADE) frees seats and does emit NOTIFY (the trigger clears `held_until` when `hold_id` becomes NULL).
- The notify payload `status` is already the public state (`held`/`available`/`blocked`/`booked`); `version` is per seat, so clients drop events with a version not newer than the one they have.

- E2E global setup must not `TRUNCATE users … CASCADE`: the cascade follows `holds` → `trip_seats` (FK `hold_id`) and empties every trip's seat rows. It uses `DELETE FROM users` instead (sessions, reset tokens and holds cascade; `trip_seats.hold_id` is set to NULL), which is safe only against the dedicated E2E DBs with no customer traffic.
- EventSource cannot send the Bearer token, so the stream is public and carries no user data (no `tripId` in `seat` events either); never add user data to it.
- A seat expiring by deadline is silent until the sweeper runs, so the release broadcast lags by up to `SEAT_HOLD_SWEEP_INTERVAL`; the client's 15s grace (`EXPIRED_HOLD_GRACE_MS`) assumes it is ≤ ~10s.
- Go's TCP keepalive (~2.5 min) is what bounds a half-open LISTEN connection (no app-level liveness check).
- HTTP/1.1 allows ~6 connections per origin and each seat-map tab holds one stream: put HTTP/2 in front of the API in production.

## Key files

- `apps/blue-bus-api/migrations/000010_create_trip_seats.up.sql` (functions and triggers)
- `apps/blue-bus-api/infrastructure/realtime/` (`broker.go`, `listener.go`)
- `apps/blue-bus-api/internal/handler/seat_stream.handler.go`
- `apps/blue-bus-api/internal/worker/hold_sweeper.go`
- `apps/blue-bus-client/src/service/event-stream.ts`, `src/features/seat-hold/` (`api/seat-cache-sync.ts`, `hooks/use-seat-stream.ts`)
- `apps/blue-bus-client/e2e/seat-hold.spec.ts`
