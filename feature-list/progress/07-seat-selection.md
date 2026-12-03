# 07 — Seat selection

Spec: [features/07-seat-selection.md](../features/07-seat-selection.md)
Last updated: 2026-12-03

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (SEAT-01/03 data) | `GET /api/v1/trips/{tripId}/seats` on branch `feat/seat-hold-api`. |
| Client | done (SEAT-01..04) on `feat/seat-realtime` | Seat map, selection of 1–6 seats (`MAX_SEATS_PER_BOOKING`), mobile layout (seats tappable at 360px), live updates and conflict notice (see 09). Visual pass pending. Mockup in `.context/mockups/seat-hold/`. |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H4): A seat's state is a `trip_seats` row; held is derived from `hold_id` + `held_until > now`, never stored. The seat map reads it through `repository.SeatStateSQL`, which must agree with `TripSeat.StateAt`.
- 2026-12-02 (H5): The seat map is public, carries no user data and is `Cache-Control: no-store`. It returns the trip summary, layout, `seats[]` (`seatNo,row,col,status,version`), `seatsLeft`, `bookable` and `serverTime`. A trip that exists but is not bookable is 200 with `bookable:false`; an unknown trip is 404 `TRIP_NOT_FOUND`.
- 2026-12-02: A seat held by the caller shows as `held` like anyone else's (no user data); the client knows its own seats from `GET /holds/current`.

- 2026-12-03 (H20, H24, proposed in the plan; need sign-off): signed-out Continue goes to `/login?callbackUrl=…seats=6A,6B`; the page preselects `seats` once, keeping only still-available or own seats, capped at 6 (dropped seats are not announced). "Mine" is derived from `GET /holds/current` (the leg for this trip): own seats render selected, stay selectable and are pre-selected; the API seat map stays user-free.
- 2026-12-03: passenger count moved to seat selection (user decision); H11 pax param dropped. SEAT-02 was edited with the user's approval: the number of seats picked (1–6, README A4) is the passenger count. `toggleSeat` rejects a 7th seat as `full`, `preselect` (url `seats` or the user's own held seats) caps at 6, Continue needs at least one seat. The page reads only `seats`; a legacy `pax` is ignored. Title "เลือกที่นั่ง" with "เลือกได้สูงสุด 6 ที่"; "เลือกครบ 6 ที่แล้ว" shows while 6 are picked; the conflict alert names the lost seats only. Signed-out Continue: `/login?callbackUrl=/trips/{id}/seats?seats=6A,6B`.
- 2026-12-03 (ruling): the seat query uses `staleTime: 0`, `refetchOnMount: "always"`, `gcTime: 0` (SEAT-03). Own seats of an expired hold stay `own` only for a 15s grace (`ownSeatsFor`), then the hold query is refetched, so a real conflict is not hidden. A seat held by another customer can count as own within that grace; the API still rejects it.
- 2026-12-03 (ruling): a failing seat-map fetch for an unknown trip (404) stops stream reconnects (`useSeatStream {enabled}`).

## Open items / next steps

- [ ] Screenshot pass of the seat map states (normal, mine, conflict, closed, reconnecting) at 390px/1280px; the mobile double header bar and 44px buttons differ from the mockup's 40/36, judge on screenshots.
- [ ] Minor deferred: live regions mount pre-filled; duplicate "สรุป" accessible name; hooks/components untested (logic is unit-tested, screens by E2E); arbitrary text/radius sizes; `own` empty on first render until the effect runs.
- [ ] ATR-07 block endpoints (schema supports `blocked`) are out of scope for both PRs.

## Gotchas

- `held_until == now` counts as available.
- Times in these endpoints are UTC RFC 3339 to the second (`formatTime` in `responseForm`), unlike the auth endpoints, which marshal `time.Time` raw.
- `seatsLeft` and `serverTime` come from one snapshot; use `serverTime` to correct client clock skew.

## Key files

- `apps/blue-bus-api/internal/repository/trip_seat.implem.go`
- `apps/blue-bus-api/models/trip_seat.go` (`StateAt`)
