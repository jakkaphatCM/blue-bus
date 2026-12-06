# 14 — My Booking

Spec: [features/14-my-booking.md](../features/14-my-booking.md)
Last updated: 2026-12-06

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | `GET /api/v1/bookings?tab=&page=&perPage=` (customer only), migration 000014 (`bookings (user_id)` index). |
| Client | done | `/bookings` with two tabs, cards, user-menu link, back link on the booking page, shared "เดินทางแล้ว" status. |
| Backoffice | n/a | Admin booking view: feature 21. |

Checks: the payment E2E extension and the browser check at 390/1280/2560px are pending; the controller updates this note after running them.

## Decisions

Design: `.context/plans/2026-12-06-01-my-booking-design.md`.

- M1: a confirmed booking whose trip has run reads "เดินทางแล้ว" and sits in history, derived from time and not stored — feature 20 sets `completed` later and the UI then needs no change.
- M2: the cut-off is `max(trips.arrival_at)` of the booking's legs, not departure — a customer on the bus still finds the ticket under upcoming.
- M3: one page `/bookings`, two tabs held in the URL (`?tab=history`), pages of 10 with "ดูเพิ่ม", empty states, menu link above "บัญชี", back link on the booking page.
- M4: one list endpoint with a `tab` parameter; the server sorts a booking into a tab with its own `now`, orders and pages in SQL, and returns a light summary — rejected: returning full bookings (signs every QR, unbounded, device clock picks the tab) and two endpoints (same as one, more routes).
- M5: never-paid bookings (`expired`, replaced `cancelled`) stay in history with their own status but render muted, with no total and no action — MYB-02 asks for them, and trips actually taken should stand out.
- M6: history is ordered by `created_at` desc, then `id` desc, not by travel date — otherwise an unpaid booking for next week sits above yesterday's trip and the order shifts as time passes.

## Open items / next steps

- [ ] Cancellation reason to tell a replaced booking apart from a customer-cancelled one: feature 15.
- [ ] `completed` is set by feature 20; until then "เดินทางแล้ว" is derived (M1).

## Gotchas

- `cancelled` already happens today: a new hold replacing a live pending booking with consent (B6) sets it. History therefore holds many never-paid `expired`/`cancelled` bookings.
- There is no component-test library, so card logic lives in the pure `summaryCardModel` and is unit-tested there.
- Offset paging can show a booking twice when it moves tabs between two "ดูเพิ่ม" clicks; the client de-duplicates by `id`.
- `page` is capped at 1,000,000 (`maxBookingPage` in the handler) so `(page-1)*perPage` cannot overflow.
- Each listed booking is paired with the `receivedAt` of its own page (`BookingListItem`), so a card's countdown pairs its `serverTime` with the response it came from.
- The "จองเมื่อ" line uses `formatDate` + `formatClock` (as in the mockup, no weekday).
- A pending card that expired on screen (countdown reached zero) shows `myBookings.expiredAt` ("หมดเวลาชำระเมื่อ …"); the server only moves it to history on the next refetch.
- `.playwright-mcp/` is not git-ignored; never stage it.

## Key files

- `apps/blue-bus-api/internal/handler/booking_list.go`
- `apps/blue-bus-api/migrations/000014_*`
- `apps/blue-bus-client/src/features/booking/components/my-bookings-page.tsx`
- `apps/blue-bus-client/src/features/booking/components/booking-summary-card.tsx`
- `apps/blue-bus-client/src/features/booking/utils/booking-list.ts`
- `apps/blue-bus-client/e2e/payment.spec.ts`
