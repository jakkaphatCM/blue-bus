# 24 — Passenger manifest

Spec: [features/24-passenger-manifest.md](../features/24-passenger-manifest.md)
Last updated: 2026-12-07

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | `GET /api/v1/trips/:tripId/manifest` (Admin and Staff, Staff through `CanAccessTrip`). |
| Client | n/a | Customers never use this screen. |
| Backoffice | done, PR #TBD | Staff manifest with client-side search and history tab; Admin read-only box and passengers page. |

## Decisions

- 2026-12-07: Manifest lists tickets `valid`|`used` on a confirmed booking plus any ticket with a check-in row; `total` counts the listed rows, `checkedIn` counts check-in rows. A booking cancelled after check-in still lists its passenger as the boarding record.
- 2026-12-07: Rows sort by `bus_seats.row_no, col_no` (2A before 10A), not by string. No email, phone or ID number is returned.
- 2026-12-07: The manifest also carries `allowedSteps` and `overdue` (same rules and shape as the Staff trip list, computed at `serverTime`), so the Staff trip page needs one request for its status step button.
- 2026-12-07: MAN-03 search is client-side in part 2; MAN-02 seat map is not in part 1.
- 2026-12-07: The manifest polls every 10s and stops polling on a 404 (an uncovered or deleted trip). The Admin box is injected into the trip page through a slot prop, so `trips` never imports `check-in`.

## Open items / next steps

- [x] Backoffice manifest with client-side search; Admin read-only box on the trip page (part 2)
- [ ] MAN-02 seat-information view

## Gotchas

- Admin reads only; Admin has no check-in routes.

## Key files

- `apps/blue-bus-api/internal/repository/checkin.implem.go`: `manifestPredicate`, `Manifest`, `History`
- `apps/blue-bus-api/internal/usecase/checkin.implem.go`: `Manifest`, `History`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
