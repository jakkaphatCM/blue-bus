# 25 — Check-in

Spec: [features/25-check-in.md](../features/25-check-in.md)
Last updated: 2026-12-07

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | `POST /staff/trips/:tripId/check-ins` (single or whole booking), `GET /trips/:tripId/check-ins` history, `checkedInAt` on ticket reads. CHK-09 undo not built. |
| Client | done, PR #TBD | E-ticket and tickets list show `checkedInAt` (CHK-04); the API already returns it on booking reads. |
| Backoffice | done, PR #TBD | Row, booking and whole-booking check-in from the lookup dialog; E2E in `trip-page.spec.ts`. Part 3 adds the camera scanner where relevant. |

## Decisions

- 2026-12-07: Check-in window opens 2h before departure and closes when the trip is `departed`/`completed`; an overdue `scheduled` trip stays open (A6).
- 2026-12-07: All tickets in one request must belong to one booking; a concurrent second request waits on the booking lock and reads `already_checked_in` with the first one's time and staff (CHK-02).
- 2026-12-07: `ticket_check_ins.staff_user_id` is `DEFERRABLE INITIALLY DEFERRED` — a plain FK broke the E2E `DELETE FROM users` (staff rows can go before the customer cascade reaches the check-ins).
- 2026-12-07: A check-in row is never removed; a later cancel leaves it, and the customer's `checkedInAt` comes from the row whatever the ticket status.
- 2026-12-07: A ticket of a booking with no leg on the selected trip is refused as `VALIDATION_FAILED` / `INVALID_VALUE` on `ticketIds`, the same as an unknown one.

## Open items / next steps

- [x] Backoffice check-in actions, history tab, E2E (part 2)
- [x] Client `checkedInAt` display (part 2)
- [ ] CHK-09 undo (P2, not planned)

## Gotchas

- Lock order and trip access: see the Check-in bullet in CLAUDE.md.

## Key files

- `apps/blue-bus-api/internal/usecase/checkin_rules.go`, `checkin.implem.go`
- `apps/blue-bus-api/internal/repository/checkin.implem.go`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
- `apps/blue-bus-api/migrations/000020_*`
