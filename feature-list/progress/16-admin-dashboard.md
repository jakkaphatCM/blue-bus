# 16 — Admin dashboard

Spec: [features/16-admin-dashboard.md](../features/16-admin-dashboard.md)
Last updated: 2026-12-11

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, PR #41 (open) | Branch `feat/admin-dashboard-api`: `GET /admin/bookings/summary` and `GET /admin/dashboard`. |
| Client | n/a | |
| Backoffice | not started | |

## Decisions

Design: `.context/plans/2026-12-11-03-admin-dashboard-design.md` (mockup `.context/mockups/admin-dashboard/frames.html`, git-ignored; frames A1 desktop, A2v2 mobile).

- 2026-12-11 (user): ADB-01 has its own travel-date range control on the dashboard, and each count links to the booking list with the same filter.
- 2026-12-11 (user): revenue is by payment date, fixed periods today / 7 days / all time, independent of the range control; it counts confirmed bookings including travelled ones, excludes cancelled and expired, so a booking cancelled later leaves the revenue of the day it was paid.
- 2026-12-11 (user): upcoming trips are only `scheduled` trips still ahead (cancelled and overdue excluded), ordered by departure, 10 rows, each with time, route with provinces, plate and sold/capacity.
- 2026-12-11 (user): check-in today is one total, "เช็กอินแล้ว X / Y คน", across every non-cancelled trip departing today (Bangkok), with the Staff view's counter; no link, because no page shows those numbers (see ADB-04).
- 2026-12-11 (user): API approach 1, two endpoints (summary and dashboard).
- 2026-12-11 (user): layout A, desktop A1 and mobile A2v2.
- 2026-12-11 (user): the bookings card's second preset is "7 วันข้างหน้า" (today to today+6, upcoming travel days), so it never shares a name with revenue's "7 วันล่าสุด" (past).

## Open items / next steps

- [ ] Index on `bookings(confirmed_at)` if revenue gets slow.
- [ ] Per-trip check-in counts on the admin trip list (would let the check-in card link).

## Gotchas

- The router test harness `routers/seat_hold_integration_test.go` (`newHoldHarness`) registers every route family by hand, so a new route needs a line there too (the dashboard router was added to it).
- The summary's counts are pinned to `adminStatusPredicates` (`TestAdminSummaryStatuses_MatchPredicates`) and to the list (`TestAdminBookingSummary_MatchesListCounts`), so do not add a separate status rule. Revenue has its own rule (stored `confirmed`/`completed` by `confirmed_at`, Bangkok days), deliberately not the shown status (it must keep travelled bookings).

## Key files

All under `apps/blue-bus-api/`:

- `internal/repository/booking_admin.go`: `AdminSummary`, `adminSummaryStatuses`, `Revenue`.
- `internal/repository/trip.implem.go`: `NextScheduled`, `IDsDepartingBetween`.
- `internal/usecase/admin_dashboard.{usecase,implem}.go`: `AdminDashboardUsecase.Get`, `dashboardPeriods`; `admin_booking.implem.go` for the summary.
- `internal/handler/admin_booking.handler.go` (`Summary`, `parseAdminBookingFilter`) and `admin_dashboard.handler.go`.
- `internal/domain/responseForm/admin_dashboard.go` and `admin_booking.go`; routers `routers/admin_dashboard.router.go`, `admin_booking.router.go`.
- Wiring in `cmd/app/serve.go`.
