# 24 — Passenger manifest

Spec: [features/24-passenger-manifest.md](../features/24-passenger-manifest.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | `GET /api/v1/trips/:tripId/manifest` (Admin and Staff, Staff through `CanAccessTrip`). MAN-02 (2026-12-17, branch `feat/manifest-seat-view`): the manifest also carries `layout`. |
| Client | n/a | Customers never use this screen. |
| Backoffice | done, PR #27 | Staff manifest with client-side search and history tab; Admin read-only box and passengers page. MAN-02 (2026-12-17): the "ผังที่นั่ง" tab on the Staff trip page. |

## Decisions

- 2026-12-07: Manifest lists tickets `valid`|`used` on a confirmed booking plus any ticket with a check-in row; `total` counts the listed rows, `checkedIn` counts check-in rows. A booking cancelled after check-in still lists its passenger as the boarding record.
- 2026-12-07: Rows sort by `bus_seats.row_no, col_no` (2A before 10A), not by string. No email, phone or ID number is returned.
- 2026-12-07: The manifest also carries `allowedSteps` and `overdue` (same rules and shape as the Staff trip list, computed at `serverTime`), so the Staff trip page needs one request for its status step button.
- 2026-12-07: MAN-03 search is client-side in part 2; MAN-02 seat map is not in part 1.
- 2026-12-17: MAN-02 exists so Staff can count heads on the bus before it leaves and see **who has not arrived** (user). The seat map shows three looks: not arrived (solid `pending`, with a "!"), checked in (`success-subtle`, with a ✓) and empty (faint). Counts are by seat.
  - Tapping a seat opens a card. Its check-in button follows the same rules as the list (the user wanted to check someone in on the spot).
  - Held, blocked and awaiting-payment seats read as empty.
  - It is Staff only; Admin keeps `/admin/trips/:id/seats`.
- 2026-12-17: The seat positions ride on the manifest (`layout`: `rows`, `aisleAfterCol`, `seats[{seatNo,row,col}]`), read in the same snapshot as the rows (user's choice of approach A).
  - The map, the counts and the list therefore always show the same moment and share the 10 s poll.
  - Rejected: joining the public seat map in the browser, because two polls can disagree.
  - Rejected: the Admin seat endpoint, which is Admin only and would also hand out references for held seats.
- 2026-12-17: The bus drawing is shared: `src/components/seat-grid.tsx` (`SeatGrid`, `seatRows`). The Admin seat page uses it unchanged.
- 2026-12-07: The manifest polls every 10s and stops polling on a 404 (an uncovered or deleted trip). The Admin box is injected into the trip page through a slot prop, so `trips` never imports `check-in`.

## Open items / next steps

- [x] Backoffice manifest with client-side search; Admin read-only box on the trip page (part 2)
- [x] MAN-02 seat-information view (2026-12-17, branch `feat/manifest-seat-view`). Design: `.context/plans/2026-12-17-01-seat-view-design.md`; plan: `.context/plans/2026-12-17-02-seat-view.md`; mockup: `.context/mockups/seat-view/`; screenshots: `.context/screenshots/seat-view/`.

## Gotchas

- Admin reads only; Admin has no check-in routes.

## Key files

- `apps/blue-bus-api/internal/repository/checkin.implem.go`: `manifestPredicate`, `Manifest`, `History`
- `apps/blue-bus-api/internal/usecase/checkin.implem.go`: `Manifest`, `History`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
