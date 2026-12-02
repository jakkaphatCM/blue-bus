# 03 — Bus search

Spec: [features/03-bus-search.md](../features/03-bus-search.md)
Last updated: 2026-12-02

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (SRCH-01/02) | `GET /api/v1/stations` and `GET /api/v1/trips` on branch `feat/seat-hold-api`. |
| Client | not started | Search form, results page, SRCH-03 and SRCH-04 come with PR2 (`feat/seat-realtime`). |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H9): One-way search is `GET /api/v1/trips?from=&to=&date=` (station public IDs, Bangkok date, all required), no pagination, ordered by departure, filtered by `BookableTrips(now)`. The passenger count stays on the client (a trip is selectable when `seatsLeft >= pax`). Validation errors are 400 `VALIDATION_FAILED` with `fields[]` (`SAME_AS_ORIGIN`, `STATION_NOT_FOUND`, `DATE_IN_PAST`).
- 2026-12-02 (H14): `GET /api/v1/stations` returns active stations only, ordered by `name_th`. One passenger count 1–6, no adult/child/senior types. The round-trip toggle is drawn in the mockup but PR2 enables one-way only.
- 2026-12-02 (RTE-02): Search also requires `routes.status = active` (`TripRepository.SearchBookable`) so trips on an inactive route leave results. `BookableTrips` and `IsBookable` are unchanged, so such a trip can still be held by someone who has its ID.

## Open items / next steps

- [ ] PR2: search form, results page, SRCH-03 empty/error states, SRCH-04 shareable state (`/trips?from=&to=&date=&pax=`).
- [ ] Round-trip search comes with feature 06; it must check the reverse route exists (see 18).

## Gotchas

- Search trips depart "within that Bangkok date" and must be more than 15 minutes away, so late-day results for today can be empty.
- Seat counts in results use the same `SeatStateSQL` as the seat map; do not add a second definition.

## Key files

- `apps/blue-bus-api/routers/catalogue.router.go`
- `apps/blue-bus-api/internal/repository/trip.implem.go` (`SearchBookable`)
