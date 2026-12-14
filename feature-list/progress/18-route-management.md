# 18 — Route management

Spec: [features/18-route-management.md](../features/18-route-management.md)
Last updated: 2026-12-14

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #43) | Admin route list/detail/create/edit/deactivate/activate/delete under `/api/v1/admin/routes` with `.Doc`, the rules in `catalogue_rules.go`, and the route `FOR SHARE` lock on slot, generation, one-off trip and trip edit writes, on branch `feat/catalogue-admin-api`. |
| Client | n/a | |
| Backoffice | done, merged (PR #44) | List (tabs, search, table/cards), detail with info, status and blockers, create with the reverse, station edit, deactivate/activate/delete, on branch `feat/catalogue-admin-backoffice`. |

## Decisions

Design: `.context/plans/2026-12-13-01-station-route-management-design.md` (decisions 1-8 under "Decisions (user)").

- 2026-12-13 (user): features 19 and 18 are built together; buses (17) come next, separately.
- 2026-12-13 (user): route deactivation is option B: refused while an active timetable slot or a future `scheduled` trip exists, with every blocker listed and linked; the Admin clears them through slot-disable and trip-cancel.
- 2026-12-13 (user): the rules were accepted as a set: create needs active stations and offers "create the reverse" (checked by default), origin/destination change only while the route has no trips and no slots, reactivation needs both stations active, delete only with no trip and no slot.
- 2026-12-13 (user): backoffice layout is list plus detail page (A); mobile shows cards and sheets.
- 2026-12-13 (user): the route detail lists every blocking future trip, unpaged, each linking to `/admin/trips/[tripId]`.

- 2026-12-06: A read-only admin list exists for the timetable picker: `GET /api/v1/admin/routes`. No route CRUD yet.
- 2026-12-02 (C5): One row per direction; no auto-created reverse. `origin <> destination` and the (origin, destination) pair is unique. A route has no name, price, duration or stops (price and times live on the trip). The seed creates both directions of each pair. Round trip = one booking, two legs, one ticket per passenger per leg; that belongs to feature 10, not here.
- 2026-12-13: the `createReverse` option on route create supersedes C5's "no auto-created reverse": create can add the reverse in the same transaction.
- 2026-12-13 (PR 2): the catalogue query keys, list query (`?q=&status=`) and refusal-reason helpers shared by the station and route pages live in `apps/blue-bus-backoffice/src/lib` (`catalogue-keys.ts`, `catalogue-query.ts`, `catalogue-block.ts`), because one feature folder cannot import another.
- 2026-12-13 (user, PR 2): long lists collapse after screenshots: the route's deactivate blockers show the first 5 upcoming trips and the station's routes card the first 8, then "แสดงทั้งหมด (n)" expands the rest in place (`ShowAllToggle`, `visibleRows`).
- 2026-12-13 (PR 2): station, route, timetable slot and staff home-station lists sort in Thai dictionary order with the ICU collation `th-TH-x-icu` (`repository.ThaiCollate`); Postgres must be built with ICU (the official `postgres:17` image is).
- 2026-12-13 (PR 2): the route arrow is drawn as an icon (`RouteArrow`, with an sr-only "→"), because IBM Plex Sans Thai has no arrow glyph.
- 2026-12-13 (PR 2): the slot form's route picker and the staff home-station picker refetch on every mount (`refetchOnMount: "always"`), so a route or station created or deactivated on the catalogue pages shows up at once.
- 2026-12-13 (PR 2): fixed in passing: the trip page read `TRIP_NOT_DELETABLE`'s reason from `field` instead of `code`, so every trip-delete refusal showed the generic sentence; found by reading the code, not by a test.
- 2026-12-13 (PR 2): editing the stations of a route whose current origin or destination is inactive keeps that station in its picker, labelled "(ปิดใช้งาน)" (`withCurrentEnds`), so the picker is not blank and the duplicate check still sees it. A `ROUTE_STATION_INACTIVE` refusal names the end from `fields[0].field` (`routeRefusal`) and gets no "ข้อมูลอัปเดตแล้ว" suffix.

## Open items / next steps

- [x] RTE-02 (2026-12-13): decided in the design (option B for deactivate; edit and delete need no trip and no slot).
- [x] RT-01 (2026-12-08, feature 06): no separate check. A route with no reverse returns no return trips, so the RT-05 "no return" state shows with "จองเที่ยวเดียว". The user accepted that instead of an API check.
- [x] Handlers, routes and OpenAPI for list/create/update (PR 1, 2026-12-13).
- [x] Backoffice route pages (PR 2, `feat/catalogue-admin-backoffice`, 2026-12-13).

## Gotchas

- Trip search (`TripRepository.SearchBookable`) hides trips on routes with `status != active`. Resolved in RTE-02: `BookableTrips` stays route-blind, because a route can only be deactivated with no active slot and no upcoming trip, and every write that puts a slot or trip on a route takes it `FOR SHARE` first; an inactive route therefore has no upcoming trip by construction.
- "Upcoming" is any non-`cancelled` trip whose departure is still ahead, including `departed` and `completed` (an early depart within the 5m `DepartWindow` can be completed and then undone step by step to `scheduled`); `repository.UpcomingRouteTripPredicate` is its only definition, used by the list counts, the detail blockers and the write. Deactivation ignores an overdue `scheduled` trip, so trip edit refuses `ROUTE_INACTIVE` whenever the edited trip departs after now on an unusable route, changed or not.
- Slot update reads the route before the slot lock only for its public ID; the status `checkSave` judges is re-read under the route share lock (slot -> route -> buses). Trip edit takes the requested route `FOR SHARE` even when unchanged.
- `GET /admin/routes` moved from the timetable router to `catalogue_admin.router.go` and gained `q`, `status`, `counts`, `hasReverse`, `activeScheduleCount`, `upcomingTripCount`; the timetable and trip pickers ignore the new fields.
- `engine.Data.Counts` (the list's tab totals) is a local addition to the banana-vendored engine; `banana update` may drop it.
- Stations are referenced `ON DELETE RESTRICT`, so a station with routes cannot be deleted. Deactivating a station does not touch its routes; filter on station status in queries that should hide them.

## Key files

- `apps/blue-bus-backoffice/src/features/routes/` (pages, dialogs, `utils/route-form.ts`, `utils/route-status.ts`)
- `apps/blue-bus-backoffice/src/lib/catalogue-keys.ts`, `catalogue-query.ts`, `catalogue-block.ts`, `visible-rows.ts`
- `apps/blue-bus-backoffice/src/components/route-arrow.tsx`
- `apps/blue-bus-backoffice/e2e/catalogue.spec.ts`
- `apps/blue-bus-api/migrations/000005_create_routes.up.sql`
- `apps/blue-bus-api/internal/repository/route.implem.go`
- `apps/blue-bus-api/internal/repository/catalogue_admin.go` (`UpcomingRouteTripPredicate`, list query)
- `apps/blue-bus-api/internal/usecase/catalogue_rules.go`
- `apps/blue-bus-api/internal/usecase/catalogue_admin_route.go`
- `apps/blue-bus-api/internal/usecase/trip_schedule.implem.go` (route lock in slot writes and generation)
- `apps/blue-bus-api/routers/catalogue_admin.router.go`
