# 07 — Seat selection

Spec: [features/07-seat-selection.md](../features/07-seat-selection.md)
Last updated: 2026-12-02

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (SEAT-01/03 data) | `GET /api/v1/trips/{tripId}/seats` on branch `feat/seat-hold-api`. |
| Client | not started | Seat map UI (SEAT-01, 02, 04) is PR2; mockup in `.context/mockups/seat-hold/`. |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H4): A seat's state is a `trip_seats` row; held is derived from `hold_id` + `held_until > now`, never stored. The seat map reads it through `repository.SeatStateSQL`, which must agree with `TripSeat.StateAt`.
- 2026-12-02 (H5): The seat map is public, carries no user data and is `Cache-Control: no-store`. It returns the trip summary, layout, `seats[]` (`seatNo,row,col,status,version`), `seatsLeft`, `bookable` and `serverTime`. A trip that exists but is not bookable is 200 with `bookable:false`; an unknown trip is 404 `TRIP_NOT_FOUND`.
- 2026-12-02: A seat held by the caller shows as `held` like anyone else's (no user data); the client knows its own seats from `GET /holds/current`.

## Open items / next steps

- [ ] PR2: seat map page, selection up to `pax`, mobile layout (SEAT-02, SEAT-04).
- [ ] ATR-07 block endpoints (schema supports `blocked`) are out of scope for both PRs.
- [ ] Live updates through SSE (feature 09, PR2); use each seat's `version` to ignore stale events.

## Gotchas

- `held_until == now` counts as available.
- Times in these endpoints are UTC RFC 3339 to the second (`formatTime` in `responseForm`), unlike the auth endpoints, which marshal `time.Time` raw.
- `seatsLeft` and `serverTime` come from one snapshot; use `serverTime` to correct client clock skew.

## Key files

- `apps/blue-bus-api/internal/repository/trip_seat.implem.go`
- `apps/blue-bus-api/models/trip_seat.go` (`StateAt`)
