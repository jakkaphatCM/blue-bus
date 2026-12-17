# 25 — Check-in

Spec: [features/25-check-in.md](../features/25-check-in.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | `POST /staff/trips/:tripId/check-ins` (single or whole booking), `GET /trips/:tripId/check-ins` history, `checkedInAt` on ticket reads. CHK-09 undo not built. |
| Client | done, PR #27 | E-ticket and tickets list show `checkedInAt` (CHK-04); the API already returns it on booking reads. |
| Backoffice | done, PR #27; scanner (part 3) PR #28 | Row, booking and whole-booking check-in from the lookup dialog; E2E in `trip-page.spec.ts`. Part 3: camera scanner with check-in method `qr`. |

## Decisions

- 2026-12-07: Check-in window opens 2h before departure and closes when the trip is `departed`/`completed`; an overdue `scheduled` trip stays open (A6).
- 2026-12-07: All tickets in one request must belong to one booking; a concurrent second request waits on the booking lock and reads `already_checked_in` with the first one's time and staff (CHK-02).
- 2026-12-07: `ticket_check_ins.staff_user_id` is `DEFERRABLE INITIALLY DEFERRED` — a plain FK broke the E2E `DELETE FROM users` (staff rows can go before the customer cascade reaches the check-ins).
- 2026-12-07: A check-in row is never removed; a later cancel leaves it, and the customer's `checkedInAt` comes from the row whatever the ticket status.
- 2026-12-07: A ticket of a booking with no leg on the selected trip is refused as `VALIDATION_FAILED` / `INVALID_VALUE` on `ticketIds`, the same as an unknown one.
- 2026-12-07: Scanner flow: verify, verdict sheet, check-in with method `qr`; "สแกนต่อ" keeps the camera open. The same code is ignored for 3 s after resuming, so the sheet closing does not rescan the ticket still in frame.
- 2026-12-07: The camera runs only while the check-in window is open and stops when the detector cannot load. "พิมพ์เลขการจอง" goes to the trip page with `?lookup=1`, which focuses the reference field.
- 2026-12-07: Scan button states on the trip page: a link when open, disabled with the opening time when `notYet`, hidden when closed, cancelled or for Admin.
- 2026-12-07: The verdict card follows the C6/C7 mockups (white card, filled icon; the compact done card is green).

## Open items / next steps

- [x] Backoffice check-in actions, history tab, E2E (part 2)
- [x] Client `checkedInAt` display (part 2)
- [x] Camera scanner (part 3)
- [x] Accepted (2026-12-17): CHK-09 undo (P2, not planned)
- [ ] The full-screen scanner overlay does not make the shell inert and has no heading in camera mode.
- [ ] `useCamera` status can read a stale "live" or "denied" for a moment after the window reopens.
- [x] A native `getSupportedFormats` rejection falls back to the ponyfill (`qr-detector.ts`). Verified 2026-12-17.
- [x] The detector load error is logged (`console.warn` in `use-qr-scan.ts`). Verified 2026-12-17.

## Gotchas

- Lock order and trip access: see the Check-in bullet in CLAUDE.md.

## Key files

- `apps/blue-bus-api/internal/usecase/checkin_rules.go`, `checkin.implem.go`
- `apps/blue-bus-api/internal/repository/checkin.implem.go`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
- `apps/blue-bus-api/migrations/000020_*`
