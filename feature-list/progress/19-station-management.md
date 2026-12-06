# 19 — Station management

Spec: [features/19-station-management.md](../features/19-station-management.md)
Last updated: 2026-12-06

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress | Schema (`stations`), model, repository and seed done (branch `feat/catalogue-api`). No handlers or routes yet. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

- 2026-12-06: No station endpoint yet; the timetable picker reads stations through the read-only `GET /api/v1/admin/routes` (each route carries its origin and destination station).

- 2026-12-02 (C4, superseded 2026-12-03 by uniqueness per province, migration 000011; signed off by the user 2026-12-03): `name_th` is required and unique case-insensitively; `name_en` is optional and unique case-insensitively when present (both on `lower(btrim(...))`). `province` and `address` are required, single language. `status` is active/inactive. Routes reference stations `ON DELETE RESTRICT`; no soft delete.
- 2026-12-02: Seed has one inactive station (Nakhon Ratchasima) with no routes, to exercise the inactive filter in search.
- 2026-12-03: Station names no longer repeat the city ("หมอชิต 2", not "กรุงเทพฯ (หมอชิต 2)"); the province says it, and several provinces share a name such as "บขส. 2". Migration 000011 therefore scopes both unique indexes to `(lower(btrim(province)), lower(btrim(name)))`, keeping the index names so `ErrStationNameTaken` still maps them. STN-01's "name is unique" is read as unique within a province (signed off by the user 2026-12-03). The seed also refreshes a changed `name_en` on a row already under its current name; names never repeat the province (Phayao is "บขส. 1", formerly "บขส. พะเยา"). The repository looks stations up with `FindByName(province, nameTH)` and has `Rename`.
- 2026-12-03: Seed stations carry a stable `Key` (route pairs refer to it) and `FormerTH` names. A row still under a former name is renamed in place (same public ID), so existing databases are upgraded by re-running `task seed`, never duplicated. Bangkok (หมอชิต 2, สายใต้ใหม่, เอกมัย) and Chiang Mai (อาเขต, ช้างเผือก) have several stations.

## Open items / next steps

- [ ] STN-03: deactivation rule (what happens to routes and future trips of a station being deactivated).
- [ ] Handlers, routes and OpenAPI for list/create/update.

## Gotchas

- Uniqueness is on `lower(btrim(...))` within a province, so `"พัทยา "` and `"PATTAYA"` clash with existing names in the same province. The seed looks up by the same expression and skips instead of failing.
- Migration 000011's down fails while two provinces share a station name; rename those first.

## Key files

- `apps/blue-bus-api/migrations/000004_create_stations.up.sql`
- `apps/blue-bus-api/migrations/000011_scope_station_names_to_province.up.sql`
- `apps/blue-bus-api/migrations/000011_scope_station_names_to_province.down.sql`
- `apps/blue-bus-api/internal/repository/station.implem.go`
