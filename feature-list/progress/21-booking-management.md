# 21 — Booking management

Spec: [features/21-booking-management.md](../features/21-booking-management.md)
Last updated: 2026-12-11

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (PR 1, branch `feat/booking-management-api`) | Admin list, detail with timeline, cancel with refund and email, migration 000022. |
| Client | n/a | Already renders reason `admin`. |
| Backoffice | not started (PR 2, `feat/booking-management-backoffice`) | Bookings list (L1), detail (D1), cancel dialog, trip page link, Admin ticket PDF button. |

## Decisions

Design: `.context/plans/2026-12-11-01-booking-management-design.md` (mockup `.context/mockups/booking-management/frames.html`, git-ignored).

- 2026-12-11 (user): the timeline is derived from rows that already exist plus one new actor column, `bookings.cancelled_by` — a `booking_events` table written by about 8 paths would silently go wrong if one write were missed, and every old booking would start empty.
- 2026-12-11 (user): scope is ABK-01..05 + CXL-06 + the Admin ticket PDF button, in two PRs (API, then backoffice). Layout L1 (filter bar always open) and D1 (two-column detail, one page).
- 2026-12-11 (user): Admin cancel rules: only a confirmed booking; allowed until departure, ignoring the customer's 24h cutoff, refused once departed or any passenger checked in; a note is required and Admin-only; a pending cancellation request is approved in the same transaction; the customer gets an email through the outbox.
- 2026-12-11 (call): the search also matches the booking's contact email and the account holder's name; `matchedPassenger` shows whenever the matched passenger differs from the account holder. Customers quote the email they typed at checkout.
- 2026-12-11 (call): the date filter is the travel date (first departure, Bangkok), not the booked-at date; the status filter offers `travelled`, using the customer's rule; an unknown `tripId` gives an empty list.
- 2026-12-11 (call): Admin cancel refuses a confirmed booking whose trip is already cancelled (`trip_cancelled`) — so it still ends `trip_cancelled` with the operator email once trip cancel is re-run (idempotent).
- 2026-12-11 (call): actors are `person` / `system` / `unknown`; the migration backfills only what rows prove (`customer`/`replaced` -> the booking's user, `request_approved` -> the request's `decided_by`). `trip_cancelled` and `admin` stay `unknown`: nothing recorded who. Trip cancel now records the cancelling Admin.
- 2026-12-11 (call): the Admin's note is left out of the customer email, which keeps the "cancelled by staff" notice.
- 2026-12-11 (ruling): the admin-cancel email reuses the trip-cancel email's refund wording exactly (no extra "(จำลอง)" marker) so both read alike.
- 2026-12-11 (ruling): the trip re-check uses the existing `TripRepository.LockForShare`, taken after `trip_seats`.
- 2026-12-11 (review): the attempt's late-callback flag is `late` on the wire (the design called it `lateCallback`); PR 2 reads `late`.
- 2026-12-11 (review): the list search `q` is trimmed and capped at 100 code points: longer answers `VALIDATION_FAILED` with `TOO_LONG {max:100}` on field `q`, alongside any other field error. The search box should cap its input to match.
- 2026-12-11 (ruling): admin cancel judges its re-check at a `now` read after the trip `LockForShare` (that wait can be long), but every write (refund, `cancelled_at`, request decision) uses the one `now` read after the request lock, so the timeline never shows the cancel before the approval.

## Open items / next steps

- [ ] Backoffice (PR 2): list, detail, cancel dialog, "ดูการจอง" link on the trip page, Admin PDF button, `refund_required` explanation (closes the feature 11 and 12 items). After a cancel the page must refetch on error too (see Gotchas); invalidate the cancellation-queue badge count, since a pending request may have been approved.
- [ ] Close the matching items in progress 11 and 12 when PR 2 ships.
- [ ] Deferred minors from review: no deterministic test forces both orderings of the check-in race; admin note validation exists three times (Reject, `ValidateCancellationRequest`, admin cancel), extract a helper; the detail repeats ~6 reads the booking view already did; `PaymentStatus.Valid()` sits away from its type; no index on `cancelled_by`; no handler test for `from == to`. (The post-seat-lock re-check, the note SQLSTATE, `timelineKindOrder` completeness and the list status pair are now pinned by tests.)

## Gotchas

- gorm appends named args to a `Where` string even when it has no placeholder; `adminScope` therefore adds only the predicates that contain `@now` with their args (`booking_admin.go`). Build filter args with care: a stray arg changes the SQL.
- The detail is re-read after the cancel transaction commits. If that read fails, the API answers an error although the cancel committed; a retry answers `not_confirmed`. The frontend should refetch the booking on any error.
- `MarkCancelled` / `MarkCancelledByOrder` take an actor (`*uint`); a new cancel path must pass one (nil only for expiry).
- A pre-migration cancelled booking has no actor; the timeline shows it as `unknown`.

## Key files

- `apps/blue-bus-api/migrations/000022_booking_admin.up.sql`
- `apps/blue-bus-api/internal/usecase/admin_booking.implem.go`, `admin_booking_rules.go` (`AdminCancelEligibility`, `bookingTimeline`)
- `apps/blue-bus-api/internal/repository/booking_admin.go` (`ShownPaymentStatusSQL`, list query)
- `apps/blue-bus-api/routers/admin_booking.router.go`
- `apps/blue-bus-api/third-party/mailer/templates.go` (`booking_cancelled_by_admin`)
