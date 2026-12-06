# 20 — Trip management

Spec: [features/20-trip-management.md](../features/20-trip-management.md)
Last updated: 2026-12-03

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress | Schema (`trips`), model, repository, `BookableTrips` scope, schedule planner and seed done (branch `feat/catalogue-api`). No handlers or routes yet. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

- 2026-12-02 (C7): A trip has `route_id`, `bus_id`, `departure_at`, `arrival_at` (> departure), one `price`, `status` (`scheduled`/`departed`/`completed`/`cancelled`, changed only by people, never by a job) and `booking_open` (default true). Bookable = `scheduled` AND `booking_open` AND `departure_at > now`, written once as `repository.BookableTrips(now)`. Seats left is computed later (feature 08), never stored.
- 2026-12-02 (C9): No overlapping trips per bus, as an exclusion constraint on `(bus_id, tstzrange(departure_at, arrival_at, '[)'))` where `status <> 'cancelled'`; needs `btree_gist` (migration 000008). No turnaround buffer. "Bus must be active" is a usecase rule for this feature, not a DB rule.
- 2026-12-02 (C10): Seed is a cobra `seed` command plus `task seed`, `--days` (default 14, today..today+14 in Asia/Bangkok). Idempotent: stations, routes and buses are skipped by natural key and never overwritten, except the FormerTH rename (see 19); a trip is skipped when the bus already has a trip at that departure; departures at or before `now` are not created. No users, no deletes, no `--reset`, no production guard. The whole seed runs in one transaction; `now` is a parameter of the usecase.
- 2026-12-02 (C11): Fixtures are 8 stations, 7 route pairs (14 routes), 27 buses (26 serve a service, 1 inactive), 34 trips per full day.
- 2026-12-03: Fixtures grew to 11 stations (Bangkok and Chiang Mai have several), 10 route pairs (20 routes), 35 buses (std 1–20 with std(15) inactive, vip 1–15), 46 trips per full day. New pairs: สายใต้ใหม่ ↔ ภูเก็ต บขส. 2, เอกมัย ↔ พัทยา, ช้างเผือก ↔ เชียงราย บขส. 2. New routes, services and buses are appended so existing indexes (`ClosedService`, tests) keep their meaning.
- 2026-12-02 (27-bus change): Each bus runs one trip per day, or one same-day round trip on short routes, so no bus is double-booked. That needs about 27 buses for 34 trips a day, not the 16–18 estimated at first. Long routes alternate two buses by `DayNumber` parity.
- 2026-12-02: Service 7 (Bangkok to Pattaya 06:00, standard) is created with `booking_open=false` on every date whose `DayNumber % 7 == 0`, so any 14-day window contains closed trips for the "not bookable" paths.

## Open items / next steps

- [ ] ATR-01: usecase checks (departure in the future, bus and route active) on create.
- [ ] ATR-03..07: edit, cancel, close/open booking, status changes, list filters.
- [ ] E2E seeding: reuse the seed usecase from the Playwright setups once feature 03 lands (not wired now).
- [ ] Handlers, routes and OpenAPI.
- [ ] Staff section on the trip page, on the existing assignment API of feature 22 (show home-station coverage too); grow `GET /admin/trips` (the assignment picker) into the trip list.
- [ ] Recurring timetable (user expectation, 2026-12-06): buses run the same departure times every day; the Admin sets time + weekdays and trips are created automatically, instead of only one-by-one ATR-01. Home stations need no change either way.
- [ ] Trip cancel must not rely on assignments being absent for cancelled trips: feature 22 reads trip and station status without a lock when assigning (trips are outside the seat lock order), so an assignment can land on a trip that is being cancelled. Trip cancel does not touch home stations or assignments.

## Gotchas

- `models.Trip.BookingOpen` deliberately has no GORM `default` tag, otherwise GORM would turn `false` into the DB default (true) on insert. The flip side: the Go zero value is `false`, so every create path must set `BookingOpen: true` explicitly. `TestTripRepo_BookingOpenFalsePersists` pins the first half.
- `decimal.Decimal.String()` drops trailing zeros (`"650"`). Use `StringFixed(2)` on the wire and in assertions. Round-trip tests compare with `Equal`, not strings.
- Since seat-hold (H13), bookable means `departure_at > now + 15m` (`BookingCutoff`): a departure exactly at `now + 15m` is closed (the seed still skips only departures at or before `now`). `TripRepository.Create` now also materializes the trip's `trip_seats` in the same transaction; any new trip-creation path (ATR-01) must go through it, and the migration backfilled existing trips.
- Cancelling a trip or closing booking must lock and update its `trip_seats` rows in `ORDER BY trip_id, bus_seat_id` order (see CLAUDE.md seat lock order), otherwise a concurrent `CreateHold` can slip in.
- `BookableTrips` qualifies its columns with `trips.` so joins with routes, stations or buses are not ambiguous; don't alias the trips table when reusing it.
- At 18:30 UTC the Bangkok date is already tomorrow; the planner takes "today" from `now.In(clock.Bangkok)`. Step days with `AddDate` on midnight, never `+24h`.

## Key files

- `apps/blue-bus-api/migrations/000008_create_trips.up.sql`
- `apps/blue-bus-api/internal/repository/trip.repository.go` (`BookableTrips`)
- `apps/blue-bus-api/internal/seed/` (`fixtures.go`, `plan.go`)
- `apps/blue-bus-api/cmd/app/seed.go`
