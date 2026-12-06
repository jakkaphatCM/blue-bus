# 17 — Bus management

Spec: [features/17-bus-management.md](../features/17-bus-management.md)
Last updated: 2026-12-06

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress | Schema (`buses`, `bus_seats`), models, repository and seed done (branch `feat/catalogue-api`). No handlers, routes or usecase CRUD yet. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

- 2026-12-06: Read-only admin lists exist for the timetable pickers: `GET /api/v1/admin/buses` (with availability probes) and `GET /api/v1/admin/buses/usage`. No bus CRUD yet.
- 2026-12-02 (C2): Seats are real `bus_seats` rows generated from template plus row count, so later tables can reference them by FK. Seats have no ULID; the API identifies a seat by trip public ID + `seat_no`. The layout belongs to the bus, so a trip's seat map is its bus's seats.
- 2026-12-02 (C3): Bus types are the fixed list `standard`, `vip`. Layout templates live in Go code (`internal/seatlayout`): `2-2` (A B | C D) and `2-1` (A B | C), rows 1–15, single deck. Type and template are independent. `bus_seats` stores `row_no`, `col_no`, `seat_no`; the aisle position comes from the template, not the DB.
- 2026-12-02 (C6): `plate_number` is the only identifier (no name). It is normalized (trim, collapse inner whitespace) before the unique check, and the DB CHECK refuses anything unnormalized. `capacity` is stored and set in the same transaction that generates `bus_seats` (`CreateWithSeats`). Trips reference buses `RESTRICT`; `bus_seats` reference buses `CASCADE`. A layout change regenerates seats.

## Open items / next steps

- [ ] BUS-03: decide the layout-lock rule (no layout change once bookings or future trips exist). Since seat-hold, `trip_seats_bus_seat_fk` (RESTRICT) refuses regenerating `bus_seats` once any trip of the bus exists, so a future layout change, which must delete or regenerate `bus_seats`, will hit it and surface as `repository.ErrReferenced` (`mapErr` turns SQLSTATE 23503 into it). The usecase needs its own apperror (e.g. "layout locked once trips exist") instead of a 500.
- [ ] BUS-04: images wait for feature 26.
- [ ] BUS-05: deactivation/deletion rules (trips reference buses `RESTRICT`).
- [ ] Handlers, routes and OpenAPI for list/create/update.

## Gotchas

- Postgres regex `\s` does not match NBSP, so the plate CHECK accepts a plate containing U+00A0. Go's `strings.Fields` does split on it, so normalize in Go before insert and do not rely on the CHECK alone.

## Key files

- `apps/blue-bus-api/migrations/000006_create_buses.up.sql`, `000007_create_bus_seats.up.sql`
- `apps/blue-bus-api/internal/seatlayout/`
- `apps/blue-bus-api/internal/repository/bus.implem.go`
