# 23 — Staff dashboard

Spec: [features/23-staff-dashboard.md](../features/23-staff-dashboard.md)
Last updated: 2026-12-07

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #26 | Per-row `checkedIn` / `passengers` on `GET /staff/trips`; `GET /staff/trips/upcoming`. |
| Client | n/a | Customers never use this screen. |
| Backoffice | done, PR #TBD | Staff home counts, check-in bar and upcoming section; Staff trip page. |

## Decisions

- 2026-12-07: Upcoming trips are a separate endpoint listing the next 7 Bangkok days after today (not a `days` parameter), same row shape and scope definition as today's list, ordered `departure_at, id`.
- 2026-12-07: `passengers` and `checkedIn` come from the same SQL predicate as the manifest, so the dashboard and manifest always agree.
- 2026-12-07: The "opens at" hint on a Staff home row compares `checkInOpensAt` with the device clock only for that hint; it clears on the next refetch, and the server still enforces the window.

## Open items / next steps

- [x] Backoffice Staff home counts, upcoming section and Staff trip page (part 2)

## Gotchas

- A cancelled trip must show no check-in actions in the UI (SDB-03); the API answers `trip_cancelled`.

## Key files

- `apps/blue-bus-api/internal/usecase/trip_ops.implem.go`: `StaffUpcomingTrips`, `staffViews`
- `apps/blue-bus-api/internal/repository/checkin.implem.go`: `CountsByTrips`
- `apps/blue-bus-api/routers/trip_ops.router.go`: `GET /staff/trips`, `/staff/trips/upcoming`
