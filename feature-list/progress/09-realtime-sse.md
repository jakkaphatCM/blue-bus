# 09 — Realtime seat updates (SSE)

Spec: [features/09-realtime-sse.md](../features/09-realtime-sse.md)
Last updated: 2026-12-02

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress | Event source only (branch `feat/seat-hold-api`): the `trip_seats` trigger emits `pg_notify('trip_seat_changes', …)`. No listener, broker or stream yet. |
| Client | not started | PR2. |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H10): `BEFORE UPDATE` bumps `trip_seats.version`; `AFTER UPDATE`, when `status` or `hold_id` changed, calls `pg_notify` on channel `trip_seat_changes` with `{"tripId","seatNo","status","version"}` (`status` is `held` when available with a `hold_id`). Writers emit events without application code, so Go never publishes seat events.
- 2026-12-02 (H1): PR2 (`feat/seat-realtime`) adds the SSE stream, an in-process broker, the `LISTEN` listener and the expiry sweeper.

## Open items / next steps

- [ ] PR2: listener with reconnect, broker, `GET` stream per trip, resync on reconnect (SSE-01, SSE-02, SSE-04, SSE-05); selection-conflict notice on the client (SSE-03).
- [ ] The sweeper (PR2) must free expired holds through the same lock order; the trigger then emits the release event.

## Gotchas

- Expiry by deadline changes no row, so it emits no NOTIFY: a seat becoming available because `held_until` passed is silent until the sweeper clears it or the client re-fetches. The client must also expire held seats by deadline locally.
- Deleting a hold or a user (CASCADE) frees seats and does emit NOTIFY (the trigger clears `held_until` when `hold_id` becomes NULL).
- The notify payload `status` is already the public state (`held`/`available`/`blocked`/`booked`); `version` is per seat, so clients drop events with a version not newer than the one they have.

## Key files

- `apps/blue-bus-api/migrations/000010_create_trip_seats.up.sql` (functions and triggers)
