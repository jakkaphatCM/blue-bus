# 19 — Station management

Spec: [features/19-station-management.md](../features/19-station-management.md)
Last updated: 2026-12-14

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #43) | Admin station list/detail/create/edit/deactivate/activate/delete under `/api/v1/admin/stations` with `.Doc`, the rules in `catalogue_rules.go`, `address` on every station ref and the boarding/drop-off row on the ticket PDF, on branch `feat/catalogue-admin-api`. |
| Client | done, merged (PR #45) | Boarding and drop-off addresses (`src/components/trip-stops.tsx`): seat page aside both, mobile seat card boarding only, booking page (not expired bookings) and e-ticket both. `Station` (search picker, no address) is split from `StationRef` (with address). |
| Backoffice | done, merged (PR #44) | List (tabs, search, table/cards), detail with info, status and the routes through it, create/edit with the province combobox, deactivate/activate/delete, on branch `feat/catalogue-admin-backoffice`. |

## Decisions

Design: `.context/plans/2026-12-13-01-station-route-management-design.md` (decisions 1-8 under "Decisions (user)").

- 2026-12-13 (user): features 19 and 18 are built together; buses (17) come next, separately.
- 2026-12-13 (user): the station address ships in this round on the client and on tickets (STN-01 acceptance).
- 2026-12-14: a checkout draft stored before stations carried an address still loads (`address` defaults to "" in the draft schema), so customers mid-checkout at deploy keep their typed details; the address is never read from the draft.
- 2026-12-13 (user): the rules were accepted as a set: a station is editable at any time, delete only with no route in any status and no staff home station, reactivation has no precondition.
- 2026-12-13 (user): backoffice layout is list plus detail page (A); mobile shows cards and sheets.
- 2026-12-13 (user): province is a fixed list of the 77 provinces, checked on create and when it changes, so an older row outside the list can still have its name or address edited.

- 2026-12-06: No station endpoint yet; the timetable picker reads stations through the read-only `GET /api/v1/admin/routes` (each route carries its origin and destination station).

- 2026-12-02 (C4, superseded 2026-12-03 by uniqueness per province, migration 000011; signed off by the user 2026-12-03): `name_th` is required and unique case-insensitively; `name_en` is optional and unique case-insensitively when present (both on `lower(btrim(...))`). `province` and `address` are required, single language. `status` is active/inactive. Routes reference stations `ON DELETE RESTRICT`; no soft delete.
- 2026-12-02: Seed has one inactive station (Nakhon Ratchasima) with no routes, to exercise the inactive filter in search.
- 2026-12-03: Station names no longer repeat the city ("หมอชิต 2", not "กรุงเทพฯ (หมอชิต 2)"); the province says it, and several provinces share a name such as "บขส. 2". Migration 000011 therefore scopes both unique indexes to `(lower(btrim(province)), lower(btrim(name)))`, keeping the index names so `ErrStationNameTaken` still maps them. STN-01's "name is unique" is read as unique within a province (signed off by the user 2026-12-03). The seed also refreshes a changed `name_en` on a row already under its current name; names never repeat the province (Phayao is "บขส. 1", formerly "บขส. พะเยา"). The repository looks stations up with `FindByName(province, nameTH)` and has `Rename`.
- 2026-12-03: Seed stations carry a stable `Key` (route pairs refer to it) and `FormerTH` names. A row still under a former name is renamed in place (same public ID), so existing databases are upgraded by re-running `task seed`, never duplicated. Bangkok (หมอชิต 2, สายใต้ใหม่, เอกมัย) and Chiang Mai (อาเขต, ช้างเผือก) have several stations.
- 2026-12-13 (PR 2): the catalogue query keys, list query (`?q=&status=`) and refusal-reason helpers shared by the station and route pages live in `apps/blue-bus-backoffice/src/lib` (`catalogue-keys.ts`, `catalogue-query.ts`, `catalogue-block.ts`), because one feature folder cannot import another.
- 2026-12-13 (user, PR 2): long lists collapse after screenshots: the route's deactivate blockers show the first 5 upcoming trips and the station's routes card the first 8, then "แสดงทั้งหมด (n)" expands the rest in place (`ShowAllToggle`, `visibleRows`).
- 2026-12-13 (PR 2): station, route, timetable slot and staff home-station lists sort in Thai dictionary order with the ICU collation `th-TH-x-icu` (`repository.ThaiCollate`); Postgres must be built with ICU (the official `postgres:17` image is).
- 2026-12-13 (PR 2): the route arrow is drawn as an icon (`RouteArrow`, with an sr-only "→"), because IBM Plex Sans Thai has no arrow glyph.
- 2026-12-13 (PR 2): the slot form's route picker and the staff home-station picker refetch on every mount (`refetchOnMount: "always"`), so a route or station created or deactivated on the catalogue pages shows up at once.

## Open items / next steps

- [x] STN-03 (2026-12-13): a station cannot be deactivated while an active route uses it; see the design.
- [x] Handlers, routes and OpenAPI for list/create/update (PR 1, 2026-12-13).
- [x] Backoffice station pages (PR 2, 2026-12-13).
- [x] The address on the client seat page, booking page and e-ticket (PR 3).

## Gotchas

- Uniqueness is on `lower(btrim(...))` within a province, so `"พัทยา "` and `"PATTAYA"` clash with existing names in the same province. The seed looks up by the same expression and skips instead of failing.
- Migration 000011's down fails while two provinces share a station name; rename those first.
- Province is checked against `shared/thaiprovince/provinces.json` on create and on `PATCH` only when the trimmed value differs from the stored one, so a legacy row outside the list stays editable.
- Ticket PDF: a station address may be 500 characters. The shrink ladder (`fits` in `internal/ticketpdf/layout.go`) sets the addresses smaller first, then the route and the name; cutting the addresses to a line limit with an ellipsis is only the last-resort step.
- The public search picker `GET /api/v1/stations` keeps its shape (no `address`); every other station ref carries it.
- `engine.Data.Counts` (the list's tab totals) is a local addition to the banana-vendored engine; `banana update` may drop it.

## Key files

- `apps/blue-bus-backoffice/src/features/stations/` (pages, dialogs, `utils/station-status.ts`, `utils/provinces.ts`)
- `apps/blue-bus-backoffice/src/lib/catalogue-keys.ts`, `catalogue-query.ts`, `catalogue-block.ts`, `visible-rows.ts`
- `apps/blue-bus-backoffice/e2e/catalogue.spec.ts`
- `apps/blue-bus-api/migrations/000004_create_stations.up.sql`
- `apps/blue-bus-api/migrations/000011_scope_station_names_to_province.up.sql`
- `apps/blue-bus-api/migrations/000011_scope_station_names_to_province.down.sql`
- `apps/blue-bus-api/internal/repository/station.implem.go`
- `apps/blue-bus-api/internal/usecase/catalogue_admin_station.go`
- `apps/blue-bus-api/internal/usecase/catalogue_admin_validate.go`
- `apps/blue-bus-api/shared/thaiprovince/`
- `apps/blue-bus-api/internal/ticketpdf/layout.go` (address row)
- `apps/blue-bus-api/routers/catalogue_admin.router.go`
