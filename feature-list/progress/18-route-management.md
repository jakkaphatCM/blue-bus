# 18 — Route management

Spec: [features/18-route-management.md](../features/18-route-management.md)
Last updated: 2026-12-08

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress | Schema (`routes`), model, repository and seed done (branch `feat/catalogue-api`). No handlers or routes yet. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

- 2026-12-06: A read-only admin list exists for the timetable picker: `GET /api/v1/admin/routes`. No route CRUD yet.
- 2026-12-02 (C5): One row per direction; no auto-created reverse. `origin <> destination` and the (origin, destination) pair is unique. A route has no name, price, duration or stops (price and times live on the trip). The seed creates both directions of each pair. Round trip = one booking, two legs, one ticket per passenger per leg; that belongs to feature 10, not here.

## Open items / next steps

- [ ] RTE-02: rules for editing or deleting a route that has trips.
- [x] RT-01 (2026-12-08, feature 06): no separate check. A route with no reverse returns no return trips, so the RT-05 "no return" state shows with "จองเที่ยวเดียว". The user accepted that instead of an API check.
- [ ] Handlers, routes and OpenAPI for list/create/update.

## Gotchas

- Trip search (`TripRepository.SearchBookable`) hides trips on routes with `status != active` (RTE-02); `BookableTrips` is unchanged, so a trip on an inactive route can still be held by ID. Decide in RTE-02 whether deactivating a route should block holds too.
- Stations are referenced `ON DELETE RESTRICT`, so a station with routes cannot be deleted. Deactivating a station does not touch its routes; filter on station status in queries that should hide them.

## Key files

- `apps/blue-bus-api/migrations/000005_create_routes.up.sql`
- `apps/blue-bus-api/internal/repository/route.implem.go`
