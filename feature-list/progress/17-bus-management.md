# 17 — Bus management

Spec: [features/17-bus-management.md](../features/17-bus-management.md)
Last updated: 2026-12-15

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, BUS-04 done | Bus list, detail, create, edit (plate, type, layout), activate/deactivate and delete (PR #46, branch `feat/bus-api`). Rules and lock order in CLAUDE.md "Bus management". BUS-04 images (upload, replace, remove, up to 3 per bus) in PR #48 (branch `feat/bus-images-api`), rules in CLAUDE.md "Bus images". |
| Client | n/a | Customers see bus images on the seat page while the bus's switch is on (feature 26, branch `feat/bus-images-ui`). |
| Backoffice | done, BUS-04 done (PR pending) | `/admin/buses` list (tabs, plate search, type chips), create dialog with live seat preview, detail (info, layout card and dialog, status card with booked / movable trip groups) and deactivate/activate/delete confirms (PR #47, branch `feat/bus-backoffice`). E2E `e2e/buses.spec.ts`. BUS-04: the "รูปรถ" card with the show-images switch (branch `feat/bus-images-ui`, E2E `e2e/bus-images.spec.ts`). |

## Decisions

- 2026-12-15 (BUS-04, user): customers see a bus's images only while its show-images switch is on (default off). The bus page says "รถปิดใช้งาน" everywhere, and the inactive intro names what is left (trips, or only slots).
- 2026-12-14 (BUS-04): images are `bus_images` rows (position 1..3, no reorder: upload order, replace keeps the position, delete closes the gap), written under the bus `FOR UPDATE` alone with no storage call inside it. `DeleteBus` queues its images' keys for deletion in its own transaction. An inactive bus can still edit its images. Details and decisions in `progress/26-object-storage.md`.
- 2026-12-14 (BUS-03, option 1): a layout change (template or row count) is refused once any trip of any status uses the bus, because trips copy the layout when created; `BUS_LAYOUT_LOCKED`. Rejected: allowing it when only past or cancelled trips exist.
- 2026-12-14 (BUS-05, deactivate): never refused, warn only. Slots and trips of the bus stay; generation leaves `bus_inactive` gaps. Rejected: blocking on active slots or upcoming trips.
- 2026-12-14 (BUS-05, delete, option 1): refused if any trip (any status) or any slot (any status) references the bus, as for routes; `has_trips` before `has_schedules`.
- 2026-12-14 (review): the detail's `movable` means trip edit would accept a bus change now (scheduled, no booking row, no live hold), reusing `EditLocksFor` and `Activity`, so the page never offers a move trip edit refuses. Rejected: "no booking row" alone (it missed live holds and departed trips).
- 2026-12-14 (PR 2 review): an inactive bus's detail still lists its active slots and upcoming trips (same two groups, movable rows link to trip edit, booked rows to the trip page) so the breakdown flow (deactivate, then move or cancel trips) works from that page. Not in the mockup; shown to the user in the screenshots.
- 2026-12-14 (PR 2): the "มีผู้จอง N" chip shows only when N > 0, because `movable` is also false for a live hold, an unpaid order or a departed trip.
- 2026-12-14: plate and type are editable (plate stays unique and normalized). Activating a bus generates its active slots at once, outside the transaction; a failure is only logged, the hourly worker catches up.
- 2026-12-06: Read-only admin lists exist for the timetable pickers: `GET /api/v1/admin/buses` (now with `q`, `type`, `status`, `counts`) and `GET /api/v1/admin/buses/usage`.
- 2026-12-02 (C2): Seats are real `bus_seats` rows generated from template plus row count, so later tables can reference them by FK. Seats have no ULID; the API identifies a seat by trip public ID + `seat_no`. The layout belongs to the bus, so a trip's seat map is its bus's seats.
- 2026-12-02 (C3): Bus types are the fixed list `standard`, `vip`. Layout templates live in Go code (`internal/seatlayout`): `2-2` (A B | C D) and `2-1` (A B | C), rows 1–15, single deck. Type and template are independent. `bus_seats` stores `row_no`, `col_no`, `seat_no`; the aisle position comes from the template, not the DB.
- 2026-12-02 (C6): `plate_number` is the only identifier (no name). It is normalized (trim, collapse inner whitespace) before the unique check, and the DB CHECK refuses anything unnormalized. `capacity` is stored and set in the same transaction that generates `bus_seats` (`CreateWithSeats`). Trips reference buses `RESTRICT`; `bus_seats` reference buses `CASCADE`. A layout change regenerates seats.

## Open items / next steps

- [ ] Later: swap the bus of a trip that already has sold seats (today a bus change on a trip with bookings is refused; layouts are locked once trips exist).

## Gotchas

- Backoffice: bus mutations do not invalidate the trips feature's bus picker (`tripsKeys.buses`); features cannot import each other and the picker refetches on mount (`staleTime: 0`).

- Postgres regex `\s` does not match NBSP, so the plate CHECK accepts a plate containing U+00A0. Go's `strings.Fields` does split on it, so normalize in Go before insert and do not rely on the CHECK alone.

- `task seed` matches buses by plate: renaming a seeded bus makes the next seed create a duplicate bus and duplicate active slots.

## Key files

- `apps/blue-bus-api/migrations/000006_create_buses.up.sql`, `000007_create_bus_seats.up.sql`
- `apps/blue-bus-api/internal/seatlayout/`
- `apps/blue-bus-api/internal/repository/bus.implem.go`
