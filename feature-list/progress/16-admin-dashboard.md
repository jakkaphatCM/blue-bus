# 16 — Admin dashboard

Spec: [features/16-admin-dashboard.md](../features/16-admin-dashboard.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #41) | Branch `feat/admin-dashboard-api`: `GET /admin/bookings/summary` and `GET /admin/dashboard`. |
| Client | n/a | |
| Backoffice | done, merged (PR #42) | Branch `feat/admin-dashboard-backoffice`, stacked on the API branch: `/admin` dashboard (A1 desktop, A2v2 mobile). E2E: `pnpm e2e e2e/admin-dashboard.spec.ts e2e/auth.spec.ts` 10/10 passed on 2026-12-11. |

## Decisions

Design: `.context/plans/2026-12-11-03-admin-dashboard-design.md` (mockup `.context/mockups/admin-dashboard/frames.html`, git-ignored; frames A1 desktop, A2v2 mobile).

- 2026-12-11 (user): ADB-01 has its own travel-date range control on the dashboard, and each count links to the booking list with the same filter.
- 2026-12-11 (user): revenue is by payment date, fixed periods today / 7 days / all time, independent of the range control; it counts confirmed bookings including travelled ones, excludes cancelled and expired, so a booking cancelled later leaves the revenue of the day it was paid.
- 2026-12-11 (user): upcoming trips are only `scheduled` trips still ahead (cancelled and overdue excluded), ordered by departure, 10 rows, each with time, route with provinces, plate and sold/capacity.
- 2026-12-11 (user): check-in today is one total, "เช็กอินแล้ว X / Y คน", across every non-cancelled trip departing today (Bangkok), with the Staff view's counter; no link, because no page shows those numbers (see ADB-04).
- 2026-12-11 (user): API approach 1, two endpoints (summary and dashboard).
- 2026-12-11 (user): layout A, desktop A1 and mobile A2v2.
- 2026-12-11 (user, after screenshots): between 1024 and 1279px the page is one column and the revenue and check-in cards sit side by side under the bookings card; the A1 two-column layout starts at 1280 (`xl`), because at 1024 the left column would be too narrow for the trip table.
- 2026-12-11 (call): "today" for the range is `todayInBangkok(new Date())` in the route (the Next server), like the booking list; a tab left open past Bangkok midnight calls `router.refresh()` once when the API's `serverTime` falls on a later day.
- 2026-12-11 (call): the count links and the range line are built from the range the shown summary belongs to (`fetchBookingSummary` returns it), so while a new range loads the dimmed old counts never link to the new range.
- 2026-12-11 (call): "อัปเดตเมื่อ" shows the OLDER of the two requests' `serverTime`, so a card that failed to refresh never looks fresh.
- 2026-12-11 (call): the E2E spec checks the links' URLs, not equal counts on both pages (other specs book in parallel); count equality is pinned by the Go integration tests.
- 2026-12-11 (user): the bookings card's second preset is "7 วันข้างหน้า" (today to today+6, upcoming travel days), so it never shares a name with revenue's "7 วันล่าสุด" (past).

## Open items / next steps

- [ ] Index on `bookings(confirmed_at)` if revenue gets slow.
- [ ] Per-trip check-in counts on the admin trip list (would let the check-in card link).
- [ ] Backoffice minors deferred from review: no interaction tests (preset click, custom range, retry; jsdom and Testing Library are available per file now, as the profile tests use); the custom start navigates before the end is re-picked (one extra fetch); "กำหนดเอง" stays pressed when a custom pick equals a preset; a long revenue figure might overflow at exactly 1024px (not seen at 1100); `display:grid` on the trip `ul`/`li` may drop list semantics in Safari/VoiceOver; `src/lib/bus-plate.ts` is tested only through `trips/utils/bus-label` re-export.
- [ ] API minors deferred from review: summary query field descriptions copy the list's; no `completed` fixture in the revenue test; upcoming tie order pinned only by insertion order.
- [ ] Known before this work: the shell says "Backoffice", not "Blue Bus".

## Gotchas

- The router test harness `routers/seat_hold_integration_test.go` (`newHoldHarness`) registers every route family by hand, so a new route needs a line there too (the dashboard router was added to it).
- The summary's counts are pinned to `adminStatusPredicates` (`TestAdminSummaryStatuses_MatchPredicates`) and to the list (`TestAdminBookingSummary_MatchesListCounts`), so do not add a separate status rule. Revenue has its own rule (stored `confirmed`/`completed` by `confirmed_at`, Bangkok days), deliberately not the shown status (it must keep travelled bookings).

## Key files

Backoffice (`apps/blue-bus-backoffice/`):

- `src/app/admin/page.tsx` (route, `todayInBangkok`, `parseDashboardRange`).
- `src/features/dashboard/`: `components/dashboard-page.tsx` (layout, per-card states, midnight refresh), `bookings-card.tsx`, `range-control.tsx`, `revenue-card.tsx`, `check-in-card.tsx`, `upcoming-trips-card.tsx`; `utils/range.ts`, `links.ts`, `server-day.ts`; `api/`.
- `src/app/admin/dashboard-links.test.ts` (links round-trip through the booking list's `parseBookingFilters`); `src/lib/bus-plate.ts`.
- `e2e/admin-dashboard.spec.ts`.

API, all under `apps/blue-bus-api/`:

- `internal/repository/booking_admin.go`: `AdminSummary`, `adminSummaryStatuses`, `Revenue`.
- `internal/repository/trip.implem.go`: `NextScheduled`, `IDsDepartingBetween`.
- `internal/usecase/admin_dashboard.{usecase,implem}.go`: `AdminDashboardUsecase.Get`, `dashboardPeriods`; `admin_booking.implem.go` for the summary.
- `internal/handler/admin_booking.handler.go` (`Summary`, `parseAdminBookingFilter`) and `admin_dashboard.handler.go`.
- `internal/domain/responseForm/admin_dashboard.go` and `admin_booking.go`; routers `routers/admin_dashboard.router.go`, `admin_booking.router.go`.
- Wiring in `cmd/app/serve.go`.
