# 23 — Staff dashboard

Spec: [features/23-staff-dashboard.md](../features/23-staff-dashboard.md)
Last updated: 2026-12-07

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #TBD | Per-row `checkedIn` / `passengers` on `GET /staff/trips`; `GET /staff/trips/upcoming`. |
| Client | n/a | Customers never use this screen. |
| Backoffice | not started (part 2) | Part 3 adds the camera scanner where relevant. |

## Decisions

- 2026-12-07: Upcoming trips are a separate endpoint listing the next 7 Bangkok days after today (not a `days` parameter), same row shape and scope definition as today's list, ordered `departure_at, id`.
- 2026-12-07: `passengers` and `checkedIn` come from the same SQL predicate as the manifest, so the dashboard and manifest always agree.

## Open items / next steps

- [ ] Backoffice Staff home counts, upcoming section and Staff trip page (part 2)

## Gotchas

- A cancelled trip must show no check-in actions in the UI (SDB-03); the API answers `trip_cancelled`.

## Key files

- `apps/blue-bus-api/internal/usecase/checkin_rules.go`, `checkin.implem.go`
- `apps/blue-bus-api/internal/repository/checkin.implem.go`
- `apps/blue-bus-api/routers/checkin.router.go`, `internal/handler/checkin.handler.go`
- `apps/blue-bus-api/migrations/000020_*`
