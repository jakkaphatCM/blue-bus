# 19 — Station management

Spec: [features/19-station-management.md](../features/19-station-management.md)
Last updated: 2026-12-02

## Status

| App | State | Notes |
| --- | --- | --- |
| API | in progress | Schema (`stations`), model, repository and seed done (branch `feat/catalogue-api`). No handlers or routes yet. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

- 2026-12-02 (C4): `name_th` is required and unique case-insensitively; `name_en` is optional and unique case-insensitively when present (both on `lower(btrim(...))`). `province` and `address` are required, single language. `status` is active/inactive. Routes reference stations `ON DELETE RESTRICT`; no soft delete.
- 2026-12-02: Seed has one inactive station (Nakhon Ratchasima) with no routes, to exercise the inactive filter in search.

## Open items / next steps

- [ ] STN-03: deactivation rule (what happens to routes and future trips of a station being deactivated).
- [ ] Handlers, routes and OpenAPI for list/create/update.

## Gotchas

- Uniqueness is on `lower(btrim(...))`, so `"พัทยา "` and `"PATTAYA"` clash with existing names. The seed looks up by the same expression and skips instead of failing.

## Key files

- `apps/blue-bus-api/migrations/000004_create_stations.up.sql`
- `apps/blue-bus-api/internal/repository/station.implem.go`
