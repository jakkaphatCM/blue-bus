# 20 — Trip management

Spec: [features/20-trip-management.md](../features/20-trip-management.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | part 1 done, merged (PR #19); part 2 done, merged (PR #21); part 3 done, PR #25 | Part 1: slots, generation, reconcile, admin lists, one-off trip create, seed from slots. Part 2: trip detail, edit, status, open/close booking, cancel with refunds and emails, delete, staff trips, email outbox. Part 3: ATR-07 seat blocking (admin seat map, block and unblock). |
| Client | part 2 done, merged (PR #23) | Operator-cancelled bookings show "ยกเลิกโดยผู้ให้บริการ" on the booking page and on the My Booking list card (summary carries `cancellationReason`). |
| Backoffice | part 1 done, merged (PR #20); part 2 done, merged (PR #22); part 3 done, PR #25 | Part 1: timetable route view and bus view, admin trip list, one-off trip dialog, per-module nav icons. Part 2: trip page `/admin/trips/[tripId]` (status step and undo, booking switch, seats, info, staff, danger box), edit/cancel/delete dialogs, list chips and links, Staff home `/staff` with status steps. |

## Decisions

- 2026-12-02 (C7): A trip has `route_id`, `bus_id`, `departure_at`, `arrival_at` (> departure), one `price`, `status` (`scheduled`/`departed`/`completed`/`cancelled`, changed only by people, never by a job) and `booking_open` (default true). Bookable = `scheduled` AND `booking_open` AND `departure_at > now`, written once as `repository.BookableTrips(now)`. Seats left is computed later (feature 08), never stored.
- 2026-12-02 (C9): No overlapping trips per bus, as an exclusion constraint on `(bus_id, tstzrange(departure_at, arrival_at, '[)'))` where `status <> 'cancelled'`; needs `btree_gist` (migration 000008). No turnaround buffer. "Bus must be active" is a usecase rule for this feature, not a DB rule.
- 2026-12-02 (C10, partly superseded 2026-12-06: generation runs after the catalogue transaction, see below): Seed is a cobra `seed` command plus `task seed`, `--days` (default 14, today..today+14 in Asia/Bangkok). Idempotent: stations, routes and buses are skipped by natural key and never overwritten, except the FormerTH rename (see 19); a trip is skipped when the bus already has a trip at that departure; departures at or before `now` are not created. No users, no deletes, no `--reset`, no production guard. `now` is a parameter of the usecase.
- 2026-12-02 (C11): Fixtures are 8 stations, 7 route pairs (14 routes), 27 buses (26 serve a service, 1 inactive), 34 trips per full day.
- 2026-12-03: Fixtures grew to 11 stations (Bangkok and Chiang Mai have several), 10 route pairs (20 routes), 35 buses (std 1–20 with std(15) inactive, vip 1–15), 46 trips per full day. (2026-12-06: still 46 slots, `len(seed.Slots())` = 2 per service, one daily trip each; VIP plates are `11-11NN`.) New pairs: สายใต้ใหม่ ↔ ภูเก็ต บขส. 2, เอกมัย ↔ พัทยา, ช้างเผือก ↔ เชียงราย บขส. 2. New routes, services and buses are appended so existing indexes (`ClosedService`, tests) keep their meaning.
- 2026-12-02 (27-bus change): Each bus runs one trip per day, or one same-day round trip on short routes, so no bus is double-booked. That needs about 27 buses for 34 trips a day, not the 16–18 estimated at first. Long routes alternate two buses by `DayNumber` parity.
- 2026-12-02: Service 7 (Bangkok to Pattaya 06:00, standard) is created with `booking_open=false` on every date whose `DayNumber % 7 == 0`, so any 14-day window contains closed trips for the "not bookable" paths.
- 2026-12-06: Feature 20 is split into 3 parts: (1) timetable slots, generation and API, (2) trip page and edit, status, booking open/close, cancel, delete, staff section, (3) ATR-07 — to keep each PR reviewable.
- 2026-12-06: One bus per slot (no bus pool), because seat maps, assignments and the overlap constraint are all per bus. Long routes now run one fixed bus per direction every day (the old odd/even `DayNumber` alternation is gone); no bus position or turnaround is modelled.
- 2026-12-06: Slot edit reconcile is "option 2": keep any trip with live business (confirmed booking or live hold), update price in place for a price-only change, cancel and detach when only history blocks a delete, otherwise delete. Chosen over delete-and-recreate so open seat maps, public IDs and assignments survive a price edit.
- 2026-12-06: Generation is a rolling window (approach ก): the worker fills `ScheduleHorizonDays` (14) hourly, and a slot save reconciles and generates that slot at once. Chosen over generating on demand or a fixed far horizon.
- 2026-12-06 (C10 superseded): the seed no longer runs in one transaction. Catalogue, slots and adoption of matching unlinked trips (adoption spans `max(--days, ScheduleHorizonDays)` = 14 days, the worker's window, so a short `--days` run leaves no old trip for the worker to report as `bus_busy`) commit first, then `Generate` runs with `--days` capped at `seed.MaxDays`, because `InTx` joins without a savepoint and one expected overlap would abort everything.
- 2026-12-06 (backoffice): The timetable page is a province master-detail with a search box and the provinces that need attention (slots with gaps, shown with a warning mark) pinned on top; the panel shows from 1280px, a select below that. Chosen because 20+ routes in one list are unusable.
- 2026-12-07 (backoffice): The middle of the trip list's date stepper opens a month calendar (shared `components/date-picker.tsx`, Monday-first like the timetable, Buddhist year in Thai, a "วันนี้" button), because stepping one day at a time was too slow; ‹ › still step a day. Its popover placement is shared with the dropdown (`components/use-anchored-popover.ts`).
- 2026-12-07 (backoffice): At the user's request the timetable's route view also filters by destination province (`?to=`, a dropdown above the routes listing only the destinations of the selected origin; a `to` that none of its routes reaches is ignored, and picking another origin drops it). Client-side, no API change.
- 2026-12-06 (backoffice): The bus picker asks the availability probe once departure, arrival and weekdays are complete and lists free buses first ("ว่าง"), busy ones disabled with the clash reason; the bus being edited stays pickable. A second view, "ตามรถ", shows each bus's usage timeline.
- 2026-12-06 (api + backoffice): `GET /admin/trips` is paginated when `page` is sent (`perPage` default 20, max 100, envelope `pagination`, total after the filters); without `page` it returns the whole day, which the staff picker (feature 22) relies on. `/admin/trips` keeps `?page=` (from 2) in the URL; changing the date, province, route or status returns to page 1; a page past the end jumps to the last one. Choice fields use the shared `components/dropdown.tsx` (2026-12-07: replaced the native `<select>`, whose OS menu cannot be styled; a select-only combobox with native-select keys and type-ahead, its menu a manual popover in the top layer so a scrolling dialog never clips it, routes grouped under their origin province); the pager is the shared link-based `components/pager.tsx`.
- 2026-12-06 (backoffice): Per-module sidebar icons (inline SVG, no new dependency) were added at the user's request.
- 2026-12-06 (backoffice): Utils return structured data (counts, weekdays, clash reasons) and components format the copy through next-intl, so the th/en text lives only in `messages/`.
- 2026-12-06: VIP plate class is 11 (fixed-route) instead of 30 (non-fixed): `11-1101`..`11-1115 กรุงเทพมหานคร`, renamed in place from `30-30NN` by the seed.
- 2026-12-07: Part 2 API settled: close/reopen booking stops only new holds; existing holds and bookings still confirm and pay (ATR-05). Edit with live business is time-only within the Bangkok service day and at least the latest live deadline + 5m; a bus change needs no booking rows. Edit, close and cancel set `schedule_override`; an active slot save skips overridden trips, disabling or deleting a slot still applies the rules. Cancel refunds every confirmed booking in full, is idempotent on re-run and cancels a round trip whole (superseded 2026-12-09, see below). Delete is for never-booked one-off trips. Staff may only change status (within `CanAccessTrip`).
- 2026-12-07 (ruling): Bus change keeps seat `version` (old max + 1) and migration 000019 adds a `trip_seats` DELETE trigger sending a per-trip resync, so open seat streams do not drop later events. Route/bus usability checks on edit apply only to a changed field.
- 2026-12-07 (ruling): A success payment callback for a booking of an already cancelled trip ends `refunded` (was `refund_required`); departed trips stay `refund_required`.
- 2026-12-07 (ruling): Email outbox lease is 6m (at least batch 20 x 15s send timeout) so a second instance cannot re-claim a live batch; delivery is at-least-once. Refund amounts in emails use a thousands separator (`1,300.00`).
- 2026-12-07 (backoffice, ruling): The Staff home shows the origin-province dropdown only when the day's list spans 2 or more origin provinces, because the backoffice has no staff preset to key it on (the API scopes the list itself). CASL gains action `update` on subject `TripStatus` (Staff: update; Admin: in its manage list); it gates the step buttons only, the API still checks role and `CanAccessTrip`.
- 2026-12-07 (backoffice): The "ออกแล้ว" button enables itself when `departAvailableAt` (departure - 5m) passes, through a time-boundary clock, so an open page needs no manual reload (the clock refetches at each boundary); the overdue chip uses the same clock. The Staff home also rolls to the next Bangkok day at midnight and refetches when the tab regains focus.
- 2026-12-07 (backoffice, P11): the source chip is recoloured: slot-generated and one-off trips are neutral, only "แก้ด้วยมือ" (override) is brand-coloured, since the manual state is what an Admin needs to notice.
- 2026-12-07 (backoffice): Gaps against the mockup, because the API does not return the data: no actual departed time, no result box after a cancel finishes, no weekday text for the slot link. The "ทำต่อ" bar for an unfinished cancel exists but is not covered by E2E (needs the API to stop mid-cancel).

- 2026-12-07: Seat blocking is per trip, Admin only, with no reason field, and does not set `schedule_override`; the Admin seat map refetches after a write instead of subscribing to the SSE stream.
- 2026-12-09 (design `.context/plans/2026-12-08-04-round-trip-as-two-bookings-design.md`, plan `.context/plans/2026-12-08-05-round-trip-as-two-bookings.md` (Decisions 1–10), frames `.context/mockups/round-trip-two-bookings/frames.html` O1–O11): a round trip is two bookings. Trip cancel cancels and refunds only the paid booking on that trip (its own `total`, a `booking_refunds` row); the other booking of its order stays confirmed with valid tickets. A pending order with a booking on the cancelled trip is cancelled whole (Decision 6, every booking `trip_cancelled`), and a late success of its attempt ends `refunded`. The preview's `roundTrips` count is gone; `emails` includes `PendingOrderOthers`.
- 2026-12-09 (ruling, overrides the plan's single email): one trip-cancelled email per cancelled booking. On a pending order cancelled whole, the booking on the trip lists the others (`AlsoCancelled`), each other one names it (`CancelledWith`, subject "การจองของคุณถูกยกเลิก · Your booking was cancelled", because its own trip still runs).
- 2026-12-09 (Decision 7): the edit's "round-trip leg order kept" check applies only to a still-pending order (`LiveTripBooking.PendingOrderTrips`); after payment the bookings are independent.
- 2026-12-09 (ruling): booking reads carry `tripCancelled` (own trip cancelled), so the client says "ยกเลิกโดยผู้ให้บริการ" only on the booking whose trip was cancelled.

## Open items / next steps

- [x] Part 2 API (2026-12-07, merged PR #21): schedule-override flag, trip detail with rules, edit, status, open/close booking, cancel, delete, trip list filters, email outbox. Closing booking no longer refuses an existing hold's confirm or payment (ATR-05, `StillScheduled`).
- [x] Part 2 backoffice (2026-12-07, merged PR #22): trip page, edit/cancel/delete dialogs, status buttons, staff section, Staff home.
- [x] Part 2 client (2026-12-07, merged PR #23): operator-cancelled bookings in My Booking (list card and booking page); `GET /bookings` summaries carry `cancellationReason`. Part 2 is complete; part 3 (ATR-07) is next.
- [x] Part 3: ATR-07 (2026-12-07, PR #25). Blocked seats are `TripActivity.Blocked`; reconcile treats `History || Blocked` as cancel-and-detach, so a trip with only blocked seats is never deleted.
- [x] Accepted (2026-12-17): bus position and turnaround between legs are not modelled.
- [x] `tripCancelled` has one Go definition, `ownTripCancelled` (`booking.implem.go`), used by the booking read, the list leg and the order booking (PR #31).
- [x] Backoffice for part 1: `src/features/trips/` pages for slots and trips, nav + CASL `Schedule` subject (merged PR #20).
- [x] E2E seeding: both Playwright global setups run `seed --days 2`. Verified 2026-12-17.
- [x] Staff section on the trip page (part 2 backoffice, done), on the existing assignment API of feature 22 (show home-station coverage too); `GET /admin/trips` is now the trip list and the assignment picker.
- [x] Recurring timetable (part 1, 2026-12-06): Admin sets time + weekdays per slot and trips are generated. One-off create (ATR-01) exists as `POST /admin/trips`.
- [x] Checked 2026-12-17, holds: a cancelled trip gets no status steps (`AllowedSteps`) and check-in refuses it (`JudgeTicket`), so a stray assignment grants nothing. Trip cancel must not rely on assignments being absent for cancelled trips: feature 22 reads trip and station status without a lock when assigning (trips are outside the seat lock order), so an assignment can land on a trip that is being cancelled. Trip cancel does not touch home stations or assignments.

## Gotchas

- `models.Trip.BookingOpen` deliberately has no GORM `default` tag, otherwise GORM would turn `false` into the DB default (true) on insert. The flip side: the Go zero value is `false`, so every create path must set `BookingOpen: true` explicitly. `TestTripRepo_BookingOpenFalsePersists` pins the first half.
- `decimal.Decimal.String()` drops trailing zeros (`"650"`). Use `StringFixed(2)` on the wire and in assertions. Round-trip tests compare with `Equal`, not strings.
- Since seat-hold (H13), bookable means `departure_at > now + 15m` (`BookingCutoff`): a departure exactly at `now + 15m` is closed (the seed still skips only departures at or before `now`). `TripRepository.Create` now also materializes the trip's `trip_seats` in the same transaction; any new trip-creation path (ATR-01) must go through it, and the migration backfilled existing trips.
- Cancelling a trip or closing booking must lock and update its `trip_seats` rows in `ORDER BY trip_id, bus_seat_id` order (see CLAUDE.md seat lock order), otherwise a concurrent `CreateHold` can slip in.
- `BookableTrips` qualifies its columns with `trips.` so joins with routes, stations or buses are not ambiguous; don't alias the trips table when reusing it.
- At 18:30 UTC the Bangkok date is already tomorrow; the planner takes "today" from `now.In(clock.Bangkok)`. Step days with `AddDate` on midnight, never `+24h`.
- Old seeded trips from before the timetable that don't match a slot exactly (the long routes' odd-day buses) stay as one-off trips and show as `bus_busy` gaps in the sync report until they age out (within 14 days). The seed never deletes.
- The seed re-closes Service 7's 06:00 Bangkok to Pattaya standard leg (`booking_open=false` where `DayNumber % 7 == 0`) on every run through `SetBookingOpen`, which sets `schedule_override`, so reconcile skips it.
- Editing a seeded slot's departure time makes the next seed recreate the original slot (slots are skipped by route, bus and `departure_time`).
- A kept booked trip holds its `(schedule_id, service_date)` key, so no trip is generated for that day; a hand-cancelled trip (part 2) must keep the key too, so "cancel one day" means no trip that day.
- `ServiceDate` reads back as UTC midnight; compare as `YYYY-MM-DD` strings, never as instants (see `tripDay` in `trip_schedule.implem.go`).
- Fixtures: `len(seed.Slots())` slots (2 per service, 23 services = 46), 35 buses, VIP plates `11-11NN`.
- An edited trip date keeps its original `(schedule_id, service_date)` key, so that slot day stays empty (no trip is generated for it) even though the trip now departs on another day.
- A bus change drops admin-blocked seats (the new bus's layout is copied fresh) and is refused when the trip has any booking row.
- (Superseded 2026-12-09) A round trip is two bookings: a trip cancel no longer touches the paid booking on the other trip, used tickets included.

- Bus picker (backoffice): it starts closed and the trigger opens it; a screen-reader click selects but leaves it open; Space selects without closing.
- The create-trip dialog's date is a native date input, so it shows a CE year even in Thai (the list filter is a ‹ › stepper).
- A switched-off slot's spill into the next day has an aria-label without "(off)".
- The demo seed never produces idle, off or kept slot states; check those by hand or with an E2E that creates them.
- Backoffice E2E (`e2e/trip-timetable.spec.ts`) adds a daily 02:00 slot on the first usable route, so it deletes any 02:00 slot it finds there first.

## Key files

- `apps/blue-bus-api/migrations/000008_create_trips.up.sql`
- `apps/blue-bus-api/internal/repository/trip.repository.go` (`BookableTrips`)
- `apps/blue-bus-api/internal/seed/` (`fixtures.go`, `slots.go`)
- `apps/blue-bus-api/cmd/app/seed.go`
- `apps/blue-bus-api/migrations/000017_*` (`trip_schedules`)
- `apps/blue-bus-api/internal/usecase/trip_schedule*.go`, `trip_admin*.go`
- `apps/blue-bus-api/internal/usecase/trip_schedule.implem.go` (reconcile, generate), `trip_admin.implem.go`
- `apps/blue-bus-api/internal/timetable/` (weekday and conflict maths)
- `apps/blue-bus-api/internal/worker/trip_generator.go`
- `apps/blue-bus-api/internal/seed/slots.go`
- `apps/blue-bus-api/routers/trip_admin.router.go`
