# 08 — Seat reservation

Spec: [features/08-seat-reservation.md](../features/08-seat-reservation.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (HOLD-01, 02, 04 by deadline, 05, 06, 07, 08) | `POST /api/v1/holds`, `DELETE /api/v1/holds/{holdId}`, `GET /api/v1/holds/current` on branch `feat/seat-hold-api`. Expiry sweeper added on `feat/seat-realtime` (see 09). |
| Client | done (HOLD-03/04/05/08) on `feat/seat-realtime` | `/hold` page (sign-in required, proxy + `auth()`), countdown, release, resume banner on `/` and `/trips`. HOLD-07 round-trip UI shipped with 06 (one two-leg hold call). Visual pass pending. |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H2, H3): A hold has 1–2 legs and one deadline, all-or-nothing. Leg 2's route is the reverse of leg 1's, departs at or after leg 1 arrives, and has a different trip; same seat count per leg. One active hold per user across all trips; a new hold replaces the old one in the same transaction, and a failed new hold leaves the old one untouched. Max 6 seats per leg.
- 2026-12-02 (H4): Seats are locked users row → holds row(s) → `trip_seats` in one `FOR UPDATE ORDER BY trip_id, bus_seat_id` that includes the old hold's seats (see CLAUDE.md). Claim first, then release: releasing before claiming emitted two NOTIFYs for a re-selected seat, and per-request-order locking deadlocked (40P01) in mutation checks.
- 2026-12-02 (H6): Errors are 400 `VALIDATION_FAILED`, 404 `TRIP_NOT_FOUND`, 409 `TRIP_NOT_BOOKABLE`, 409 `SEATS_UNAVAILABLE`, all with `fields[]` keyed `legs[i].…`. `params.seatNos` lists every unavailable seat in request order; a booked or blocked seat that still carries the caller's old `hold_id` counts as unavailable. TTL is `SEAT_HOLD_TTL` (default 10m, 1m–15m).
- 2026-12-02 (H7, H8): `DELETE` is owner-only and idempotent (204 for active, released or expired; 404 `HOLD_NOT_FOUND` for someone else's or unknown). Releasing an active hold whose deadline has passed sets status `released`; nobody reads status for correctness, only the deadline.
- 2026-12-02: Release locks only the caller's own hold row (`FindOwnedByPublicIDForUpdate`, filtered by `user_id`), so a stranger's hold is never locked and answers 404. `GET /holds/current` reads without locks and returns `{hold:null}` if the hold's seats vanish between its two reads. Trip objects in hold and search responses carry `layout` (`2-2`/`2-1`).
- 2026-12-02: `GET /holds/current` builds its view through `TripRepository.FindSummaryByID` (shares a private `findSummary` with `FindSummaryByPublicID`).

- 2026-12-03 (ruling): "ใช้ที่นั่งนี้" with exactly the already-held seats goes to `/hold` without a new hold, so TTL is not restarted endlessly. Cancel treats 404 `HOLD_NOT_FOUND` as success (idempotent). The countdown comes only from `expiresAt` and `serverTime` (skew-proof); the progress ring falls back to 600_000 ms (assumes the 10-minute TTL, see CLAUDE.md coupling).
- 2026-12-03: passenger count moved to seat selection (user decision); H11 pax param dropped. "เปลี่ยนที่นั่ง" and the expired "เลือกที่นั่งใหม่" link to `/trips/{tripId}/seats` with no `pax`. The API already rejects more than 6 seats per leg (`TOO_LONG` on `legs[i].seatNos`, `maxSeatsPerLeg`), so the API did not change.
- 2026-12-03: after create/release the client cancels in-flight `holds/current` fetches before `setQueryData`, so a stale refetch cannot overwrite it.

- 2026-12-10 (SEC-08, PR #36): `POST /holds` is limited to 20 requests per user per 10 minutes (`HoldCreateLimit`), checked after validation and before any lock, so a refused request leaves the current hold as it is. 429 `RATE_LIMITED` shows in the existing hold error alert.

## Open items / next steps

- [ ] `/hold` active and expired screenshots, plus the resume banner on `/` and `/trips`.
- [ ] Minor deferred: the shared clock keeps ticking past expiry while a countdown stays mounted (it stops when the last one unmounts); CTA label flickers before navigation; hook timer/invalidate wiring and error branching untested; duplicated `money()` helper (`stationName` now lives only in `lib/station-name.ts`).
- [x] HOLD-07 round-trip UI shipped with feature 06 (2026-12-08): the seat page holds both legs in one call (see progress 06).
- [x] ATR-07 block endpoints: done in feature 20 part 3 (PR #25).
- [x] Done (verified 2026-12-17: `CreateHold` re-checks `IsBookable` per leg after `LockForHold`, `hold.implem.go`). Trip cancel / close-booking (feature 20) must lock `trip_seats` in `ORDER BY trip_id, bus_seat_id`, or `CreateHold` must re-check `IsBookable` after `LockForHold`: it checks bookability before locking seats and trips are not in the lock order, so a hold can otherwise slip in.
- [x] Booking (feature 10) follows the same lock order and marks the hold `converted` (done, see 10). Payment (feature 11) must do the same.

## Gotchas

- `GET /holds/current` returns the wrapper `{hold: null}` when there is none, not 404 or an empty body.
- `held_until == now` counts as available.
- The hold response's `legs[].trip.seatsLeft` is read before the claim, so it is approximate; use the seat map and SSE (PR2) for live counts.
- The `trip_seats_bump_version()` BEFORE UPDATE trigger also nulls `held_until` when `hold_id` becomes NULL; without that, `hold_id ON DELETE SET NULL` would break `trip_seats_hold_pair_check`. So deleting a hold, or a user (users → holds CASCADE), frees their seats and emits NOTIFY.
- Times are UTC RFC 3339 to the second here, but the auth endpoints marshal `time.Time` raw.
- Money is a string: `price`, `subtotal`, `total` use `StringFixed(2)`.
- A `converted` hold keeps its seats (`hold_id` and `held_until` stay set) until payment, so seat state stays "held" and no one else can take them. It stays `converted` even when its order expires; the sweeper then releases the seats. `POST /holds` can replace it only through the pending order (`replaceOrderId`, see 10).

## Key files

- `apps/blue-bus-api/internal/usecase/hold.implem.go`
- `apps/blue-bus-api/internal/repository/` (hold and trip_seat repositories)
- `apps/blue-bus-api/migrations/000009_create_holds.up.sql`, `000010_create_trip_seats.up.sql`
