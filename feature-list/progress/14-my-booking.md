# 14 — My Booking

Spec: [features/14-my-booking.md](../features/14-my-booking.md)
Last updated: 2026-12-17
Status: done, merged (PR #13)

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done | `GET /api/v1/bookings?tab=&page=&perPage=` (customer only), migration 000014 (`bookings (user_id)` index). |
| Client | done | `/bookings` with two tabs, cards, user-menu link, back link on the booking page, shared "เดินทางแล้ว" status. |
| Backoffice | Admin booking view: feature 21, done | |

Checks (2026-12-06): `pnpm e2e` 13/13 (payment spec now walks menu → my bookings → tickets → history), run before the final fix wave. Browser check on the dev stack at 390/1280/2560px and in `en` against every mockup frame (M1–M8, D1/D2): pending countdown to zero moves the card to history within a second, awaiting button, round trip mid-journey with long labels at 390px, a travelled card and badge (trip time edited temporarily and restored), empty states, menu and back link. `pnpm build` passes (`/bookings` is dynamic).

## Decisions

Design: `.context/plans/2026-12-06-01-my-booking-design.md`.

- M1: a confirmed booking whose trip has run reads "เดินทางแล้ว" and sits in history, derived from time and not stored — feature 20 sets `completed` later and the UI then needs no change.
- M2: the cut-off is `max(trips.arrival_at)` of the booking's legs, not departure — a customer on the bus still finds the ticket under upcoming.
- M3: one page `/bookings`, two tabs held in the URL (`?tab=history`), pages of 10 with "ดูเพิ่ม", empty states, menu link above "บัญชี", back link on the booking page.
- M4: one list endpoint with a `tab` parameter; the server sorts a booking into a tab with its own `now`, orders and pages in SQL, and returns a light summary — rejected: returning full bookings (signs every QR, unbounded, device clock picks the tab) and two endpoints (same as one, more routes).
- M5: never-paid bookings (`expired`, replaced `cancelled`) stay in history with their own status but render muted, with no total and no action — MYB-02 asks for them, and trips actually taken should stand out.
- M6: history is ordered by `created_at` desc, then `id` desc, not by travel date — otherwise an unpaid booking for next week sits above yesterday's trip and the order shifts as time passes.
- Card date (agreed with the user 2026-12-06, option B2 of `.context/mockups/my-booking/date-options.html`): the first departure sits in a calendar tile (weekday / day / month with a short year, th "ธ.ค. 69", en "Dec ’26" — the apostrophe keeps it from reading as a day); a round trip dates each leg in its time line, with the year only when it differs from the tile's.
- 2026-12-07 (feature 20 part 2): a booking cancelled with `cancellationReason: "trip_cancelled"` reads "ยกเลิกโดยผู้ให้บริการ" on the booking page (badge plus grey banner: "ผู้ให้บริการยกเลิกเที่ยวนี้ คืนเงินแล้ว ฿x", or "ไม่มีการตัดเงิน" when it was never charged; the amount is the refunded payment's). The list card shows the same badge plus the refund line (the summary's `total`, since a trip cancel refunds in full); `GET /bookings` summaries now carry `cancellationReason`.

- 2026-12-09 (design `.context/plans/2026-12-08-04-round-trip-as-two-bookings-design.md`, plan `.context/plans/2026-12-08-05-round-trip-as-two-bookings.md` (Decisions 1–10), frames `.context/mockups/round-trip-two-bookings/frames.html` O1–O11): a round trip is two bookings, so My Bookings lists one card per booking with no trip-type tag (design decision 5); the per-leg list from `feat/booking-my-bookings-per-leg` was abandoned. M2's `max(trips.arrival_at)` is now the booking's own arrival. A pending card (O11) keeps the shared countdown and "ชำระเงินต่อ" to the order pay page and may name the other booking from `pendingOrder` ("การจองนี้ ฿1,300.00 + P4R9TB ฿1,300.00").
- 2026-12-09 (ruling, final review): "ยกเลิกโดยผู้ให้บริการ" shows only when `cancellationReason` is `trip_cancelled` **and** `tripCancelled` (the booking's own trip is cancelled). A booking cancelled with its pending order because the other booking's trip was cancelled reads "ยกเลิกพร้อมคำสั่งซื้อ" (link to the order page) and its action offers its own trip's seats again.

- 2026-12-10 (user, mockup W2): a card cancelled with its order reads "**ยกเลิกพร้อมคำสั่งซื้อ** เพราะผู้ให้บริการยกเลิกเที่ยว **RJ33ZR** ·" plus the money line, from the list's `cancelledWith`; the badge stays the grey "ยกเลิกแล้ว" because its own trip still runs (PR #33).

## Open items / next steps

- [x] Cancellation reason to tell a replaced booking apart from a customer-cancelled one: done in feature 15 (`cancellation_reason`).
- [x] Accepted (2026-12-17): no feature sets a booking `completed`; feature 20 completes trips only, so "เดินทางแล้ว" stays derived from the last arrival (M1, CLAUDE.md "Booking status").
- [x] The refund-owed rule and the refund amount formula each have one definition: `refundOwed` (`booking-display.ts`, replaces `bookingNotice`) and `refundAmount` (`cancellation.ts`, used by `operatorRefund` and `PaidSummary`) (PR #31). The `cancellationCard` view "unpaid" was already gone.

## Gotchas

- `cancelled` already happens today: a new hold replacing a live pending booking with consent (B6) sets it. History therefore holds many never-paid `expired`/`cancelled` bookings.
- There is no component-test library, so card logic lives in the pure `summaryCardModel` and is unit-tested there.
- Offset paging can show a booking twice when it moves tabs between two "ดูเพิ่ม" clicks; the client de-duplicates by `id`.
- `page` is capped at 1,000,000 (`maxBookingPage` in the handler) so `(page-1)*perPage` cannot overflow.
- Each listed booking is paired with the `receivedAt` of its own page (`BookingListItem`), so a card's countdown pairs its `serverTime` with the response it came from.
- The "จองเมื่อ" line uses `formatDate` + `formatClock` (as in the mockup, no weekday).
- A pending card that expired on screen (countdown reached zero) shows `myBookings.expiredAt` ("หมดเวลาชำระเมื่อ …"); the server only moves it to history on the next refetch.
- The API writes times in whole seconds (`formatTime`), so `expiresAt` reaches the client up to 1s early and a countdown can hit zero before the server deadline. The card therefore asks for the refetch 1s after zero and asks again for every new response while it still reads pending (`shouldReportExpiry`); a once-only guard left the card stuck in upcoming.
- "Paid" for the muted rule (M5) is `paymentStatus` in `succeeded`, `refund_required`, `refunded`: a success callback after the deadline leaves an `expired` booking `refund_required`, and that customer was charged, so the card shows its total.
- The list polls every second while any card awaits a payment result (`bookingListRefetchInterval`), like the booking page.

## Key files

- `apps/blue-bus-api/internal/handler/booking_list.go`
- `apps/blue-bus-api/migrations/000014_*`
- `apps/blue-bus-client/src/features/booking/components/my-bookings-page.tsx`
- `apps/blue-bus-client/src/features/booking/components/booking-summary-card.tsx`
- `apps/blue-bus-client/src/features/booking/utils/booking-list.ts`
- `apps/blue-bus-client/e2e/payment.spec.ts`
