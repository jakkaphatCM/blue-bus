# 03 — Bus search

Spec: [features/03-bus-search.md](../features/03-bus-search.md)
Last updated: 2026-12-20

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (SRCH-01/02) | `GET /api/v1/stations` and `GET /api/v1/trips` on branch `feat/seat-hold-api`. |
| Client | done (SRCH-01..04) on `feat/seat-realtime` | `/` search form, `/trips?from=&to=&date=` prefilled form + results, empty/error states, shareable URL. Visual (screenshot) pass pending. |
| Backoffice | n/a | |

## Decisions

- 2026-12-02 (H9): One-way search is `GET /api/v1/trips?from=&to=&date=` (station public IDs, Bangkok date, all required), no pagination, ordered by departure, filtered by `BookableTrips(now)`. The passenger count stays on the client (superseded 2026-12-03, see below: a trip is selectable when `seatsLeft > 0`). Validation errors are 400 `VALIDATION_FAILED` with `fields[]` (`SAME_AS_ORIGIN`, `STATION_NOT_FOUND`, `DATE_IN_PAST`).
- 2026-12-02 (H14): `GET /api/v1/stations` returns active stations only, ordered by `name_th`. No adult/child/senior passenger types; the count (1–6) is the number of seats picked (see 07). The round-trip toggle is drawn in the mockup but PR2 enables one-way only.
- 2026-12-02 (RTE-02): Search also requires `routes.status = active` (`TripRepository.SearchBookable`) so trips on an inactive route leave results. `BookableTrips` and `IsBookable` are unchanged, so such a trip can still be held by someone who has its ID.

- 2026-12-03 (H11, H21, H22; signed off by the user 2026-12-03): flow `/` → `/trips` → `/trips/[tripId]/seats` → `/hold`. Station and date use custom pickers (the native controls were replaced at the user's request); round-trip is shown but disabled (06). Code lives in client feature `trips`; shared helpers in `src/lib/{bangkok-time,money,error-messages}.ts`.
- 2026-12-03 (user decision): the trip-type toggle uses the desktop mockup order (ไป-กลับ, then เที่ยวเดียว) on every viewport; the mobile mockup's reversed order is not followed.
- 2026-12-03: passenger count moved to seat selection (user decision); H11 pax param dropped. The search form has no passenger control and its URL is `/trips?from=&to=&date=` (a legacy `pax` is ignored, so old links work). SRCH-01/SRCH-02 were edited with the user's approval: a result is disabled only when full ("เต็มแล้ว"); the "ไม่พอสำหรับ N คน" state is gone. Cards link to `/trips/{id}/seats`.
- 2026-12-03: An invalid `?date=` (e.g. `2026-13-45`) is rejected by `isDateKey` (round-trip check) instead of crashing Intl.
- 2026-12-03: The station field face and picker rows show the province as the title and the station name as the sub-line; picker rows are sorted by province, then station (`sortStations`, Thai collation). Search still matches nameTh, nameEn and province. Results header, seat and hold pages show `stationLabel` ("กรุงเทพมหานคร (หมอชิต 2)"); in English only the station part is English because the API has no English province.
- 2026-12-20 (user: the home page looked empty, content left to us): `/` gained a hero band with the coach standing on the search card, destination shortcuts, a four-step guide and three service notes. Client only, no new endpoint: the shortcuts are the active stations from `GET /api/v1/stations` (first 12 in picker order), so they carry no price and do not promise a route from every origin. A pick fills "to", frees an equal "from" and focuses the next missing field. The copy repeats two server constants: the 10-minute hold (`SEAT_HOLD_TTL`) and the 24h cancellation cutoff (`CancellationRequestCutoff`).

## Open items / next steps

- [ ] Screenshot pass at 390px and 1280px (Task 9 step 1) and user feedback; mobile tap on the trip card is only covered by E2E.
- [ ] Minor deferred: `useTripSearch` fires on raw invalid URL criteria; swap leaves stale field errors; no `h1` on `/trips`; round-trip hint is tooltip/sr-only; generic 400 in results; "today" is computed separately on server and client (midnight hydration mismatch); `multiplyMoney` does not guard non-integer n; self-authored Thai copy where the mockup has gaps (flag in PR).
- [x] Round-trip search shipped with feature 06 (2026-12-08). A missing reverse route shows the RT-05 empty state; the user accepted that instead of an API check (see progress 06).
- [x] Search-result filters and sort shipped with feature 05 (2026-12-15), see progress 05.

## Gotchas

- Search trips depart "within that Bangkok date" and must be more than 15 minutes away, so late-day results for today can be empty.
- Seat counts in results use the same `SeatStateSQL` as the seat map; do not add a second definition.

## Key files

- `apps/blue-bus-api/routers/catalogue.router.go`
- `apps/blue-bus-api/internal/repository/trip.implem.go` (`SearchBookable`)
