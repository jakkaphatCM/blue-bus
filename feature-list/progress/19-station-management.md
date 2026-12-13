# 19 — Station management

Spec: [features/19-station-management.md](../features/19-station-management.md)
Last updated: 2026-12-13

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress (PR 1) | Schema, model, repository and seed done. Admin station endpoints, rules and the `address` on station refs are in progress on branch `feat/catalogue-admin-api`. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

Design: `.context/plans/2026-12-13-01-station-route-management-design.md` (decisions 1-8 under "Decisions (user)").

- 2026-12-13 (user): features 19 and 18 are built together; buses (17) come next, separately.
- 2026-12-13 (user): the station address ships in this round on the client and on tickets (STN-01 acceptance).
- 2026-12-13 (user): the rules were accepted as a set: a station is editable at any time, delete only with no route in any status and no staff home station, reactivation has no precondition.
- 2026-12-13 (user): backoffice layout is list plus detail page (A); mobile shows cards and sheets.
- 2026-12-13 (user): province is a fixed list of the 77 provinces, checked on create and when it changes, so an older row outside the list can still have its name or address edited.

- 2026-12-06: No station endpoint yet; the timetable picker reads stations through the read-only `GET /api/v1/admin/routes` (each route carries its origin and destination station).

- 2026-12-02 (C4, superseded 2026-12-03 by uniqueness per province, migration 000011; signed off by the user 2026-12-03): `name_th` is required and unique case-insensitively; `name_en` is optional and unique case-insensitively when present (both on `lower(btrim(...))`). `province` and `address` are required, single language. `status` is active/inactive. Routes reference stations `ON DELETE RESTRICT`; no soft delete.
- 2026-12-02: Seed has one inactive station (Nakhon Ratchasima) with no routes, to exercise the inactive filter in search.
- 2026-12-03: Station names no longer repeat the city ("หมอชิต 2", not "กรุงเทพฯ (หมอชิต 2)"); the province says it, and several provinces share a name such as "บขส. 2". Migration 000011 therefore scopes both unique indexes to `(lower(btrim(province)), lower(btrim(name)))`, keeping the index names so `ErrStationNameTaken` still maps them. STN-01's "name is unique" is read as unique within a province (signed off by the user 2026-12-03). The seed also refreshes a changed `name_en` on a row already under its current name; names never repeat the province (Phayao is "บขส. 1", formerly "บขส. พะเยา"). The repository looks stations up with `FindByName(province, nameTH)` and has `Rename`.
- 2026-12-03: Seed stations carry a stable `Key` (route pairs refer to it) and `FormerTH` names. A row still under a former name is renamed in place (same public ID), so existing databases are upgraded by re-running `task seed`, never duplicated. Bangkok (หมอชิต 2, สายใต้ใหม่, เอกมัย) and Chiang Mai (อาเขต, ช้างเผือก) have several stations.

## Open items / next steps

- [x] STN-03 (2026-12-13): a station cannot be deactivated while an active route uses it; see the design.
- [ ] Handlers, routes and OpenAPI for list/create/update.

## Gotchas

- Uniqueness is on `lower(btrim(...))` within a province, so `"พัทยา "` and `"PATTAYA"` clash with existing names in the same province. The seed looks up by the same expression and skips instead of failing.
- Migration 000011's down fails while two provinces share a station name; rename those first.

## Key files

- `apps/blue-bus-api/migrations/000004_create_stations.up.sql`
- `apps/blue-bus-api/migrations/000011_scope_station_names_to_province.up.sql`
- `apps/blue-bus-api/migrations/000011_scope_station_names_to_province.down.sql`
- `apps/blue-bus-api/internal/repository/station.implem.go`
