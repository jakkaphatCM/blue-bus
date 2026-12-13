# 18 — Route management

Spec: [features/18-route-management.md](../features/18-route-management.md)
Last updated: 2026-12-13

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress (PR 1) | Schema, model, repository and seed done. Admin route endpoints, rules and the route lock on slot, trip and generation writes are in progress on branch `feat/catalogue-admin-api`. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

Design: `.context/plans/2026-12-13-01-station-route-management-design.md` (decisions 1-8 under "Decisions (user)").

- 2026-12-13 (user): features 19 and 18 are built together; buses (17) come next, separately.
- 2026-12-13 (user): route deactivation is option B: refused while an active timetable slot or a future `scheduled` trip exists, with every blocker listed and linked; the Admin clears them through slot-disable and trip-cancel.
- 2026-12-13 (user): the rules were accepted as a set: create needs active stations and offers "create the reverse" (checked by default), origin/destination change only while the route has no trips and no slots, reactivation needs both stations active, delete only with no trip and no slot.
- 2026-12-13 (user): backoffice layout is list plus detail page (A); mobile shows cards and sheets.
- 2026-12-13 (user): the route detail lists every blocking future trip, unpaged, each linking to `/admin/trips/[tripId]`.

- 2026-12-06: A read-only admin list exists for the timetable picker: `GET /api/v1/admin/routes`. No route CRUD yet.
- 2026-12-02 (C5): One row per direction; no auto-created reverse. `origin <> destination` and the (origin, destination) pair is unique. A route has no name, price, duration or stops (price and times live on the trip). The seed creates both directions of each pair. Round trip = one booking, two legs, one ticket per passenger per leg; that belongs to feature 10, not here.

## Open items / next steps

- [x] RTE-02 (2026-12-13): decided in the design (option B for deactivate; edit and delete need no trip and no slot).
- [x] RT-01 (2026-12-08, feature 06): no separate check. A route with no reverse returns no return trips, so the RT-05 "no return" state shows with "จองเที่ยวเดียว". The user accepted that instead of an API check.
- [ ] Handlers, routes and OpenAPI for list/create/update.

## Gotchas

- Trip search (`TripRepository.SearchBookable`) hides trips on routes with `status != active` (RTE-02); `BookableTrips` is unchanged, so a trip on an inactive route can still be held by ID. Decide in RTE-02 whether deactivating a route should block holds too.
- Stations are referenced `ON DELETE RESTRICT`, so a station with routes cannot be deleted. Deactivating a station does not touch its routes; filter on station status in queries that should hide them.

## Key files

- `apps/blue-bus-api/migrations/000005_create_routes.up.sql`
- `apps/blue-bus-api/internal/repository/route.implem.go`
