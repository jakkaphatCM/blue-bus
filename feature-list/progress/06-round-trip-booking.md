# 06 — Round-trip booking

Spec: [features/06-round-trip-booking.md](../features/06-round-trip-booking.md)
Last updated: 2026-12-10

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done; round trip as two bookings in PR #30 | Two-leg holds were built in 08. Since 2026-12-09 a checkout is an `orders` row with one booking per trip (migration 000021); see the decision below. |
| Client | done, PR #29; order pages in PR #30 | RT-01..05: search with a return date, two-step results, a two-tab seat page, one hold for both legs. Checkout creates an order and pays on `/orders/[id]/pay`; the receipt is `/orders/[id]`. E2E in `e2e/round-trip.spec.ts` now pays a round trip end to end and checks two bookings. |
| Backoffice | n/a | |

## Decisions

- 2026-12-15 (feature 05, user decision): on desktop the return step now shows the filter side bar like the outbound step, and the round-trip summary (`RoundTripBar`) is a bar fixed to the bottom at every width instead of a sticky right-hand aside. See progress 05.
- 2026-12-07 (design `.context/plans/2026-12-07-09-round-trip-design.md`, frames `.context/mockups/round-trip/frames.html` R1–R12):
  - **Return search is client only.** The client calls `GET /trips` twice, the second time with the route reversed. It disables a return that leaves before the outbound arrives, using `legsInOrder` (`src/features/trips/utils/legs-in-order.ts`), which mirrors Go `usecase.LegsInOrder` (`retDep >= outArr`). The hold re-checks this with `INVALID_RETURN_TRIP`. We rejected a `returnDate` search parameter because it adds API work for a one-line rule.
  - **The seat page handles 1–2 legs.** One-way is the one-leg case. We rejected a separate round-trip page because it would duplicate the hold, B6/P4 and sign-in logic.
  - **The user chose the screen layouts:**
    - results go step by step, outbound then return (not tabs);
    - seats are on one page with "ขาไป | ขากลับ" tabs (not two pages).
  - **URLs:**
    - results: `/trips?from&to&date&return=YYYY-MM-DD[&out=<tripId>]`;
    - seats: `/trips/<outId>/seats?return=<retId>[&seats=…][&returnSeats=…]`.
    - Choosing a return lives in page state only; changing the outbound clears it.
- 2026-12-08: when no return can be chosen (RT-05), the page says "ลองเปลี่ยนวันกลับ" and offers "จองเที่ยวเดียว". A route with no reverse lands here too (search finds no trips). The user chose to accept that (option ก) instead of adding an API check. The seed creates both directions, so only a one-way route an Admin creates hits this case.
- 2026-12-08 (plan `.context/plans/2026-12-08-01-round-trip.md`):
  - **Return count.** The return leg needs exactly the outbound count N, and its cap is N.
    - If the user deselects outbound seats so that fewer than the return seats remain, the return picks are cleared with a notice.
    - If an outbound seat is lost (a failed hold or live SSE), the return picks are kept and the CTA asks for more outbound seats.
  - **Running total.** It counts only the seats actually picked (`legsTotal`, in integer satang).
  - **A failed two-leg hold** drops only the lost seats from their leg and switches to the first failing tab. The user's older hold stays live, because the API rolls the whole call back. The single atomic call already meets HOLD-07: there is never a separate outbound hold.
  - **Holds and bookings as "mine".**
    - A live hold counts as "mine" (go to `/hold`) only when it covers exactly the page's legs, in order.
    - A pending booking counts as "go back to it" only when it has the same legs, in order, and the same seats. (2026-12-09: now a pending order, compared by its bookings' trips in departure order.)
    - On a one-way page of its outbound, a round-trip hold or booking is replaced only after the B6 question.
  - **Checkout draft.** The sessionStorage key is still the fixed `CHECKOUT_DRAFT_KEY`. Only the stored match value changed, to the leg trip IDs joined by "+", so old one-way drafts still match.
  - **Shared helpers.** URL helpers used by several features live in `src/lib/trip-urls.ts` (`seatsHref`, `seatsHrefForLegs`, `resultsHref`). The leg pill is `src/components/leg-chip.tsx`.
  - **Labels.** New UI uses "ขาไป / ขากลับ". The existing `/hold` copy keeps "เที่ยวไป / เที่ยวกลับ".

- 2026-12-09 (user, scope change; design `.context/plans/2026-12-08-04-round-trip-as-two-bookings-design.md`, plan `.context/plans/2026-12-08-05-round-trip-as-two-bookings.md` (Decisions 1–10), frames `.context/mockups/round-trip-two-bookings/frames.html` O1–O11): **a round trip is two bookings bought in one checkout.** RT-04 was rewritten (the old "one booking, two legs, cancelled whole" is gone).
  - Decisions 1–3 (user): two real bookings and one payment; before payment they are one unit (one deadline; they expire, are cancelled and are replaced together); a payment confirms both or neither and is refunded in full otherwise.
  - Decision 4–6: an `orders` table owns the pre-payment rules (chosen over "bookings sharing a hold"); the order page is the receipt; after payment only the order page shows the two were bought together.
  - Decision 8: "ขาไป / ขากลับ" leave every post-payment surface (booking page, e-ticket, PDF, My Bookings, order page). The pre-payment pages (seats, hold, checkout, pay) keep them.
  - Decision 10 (user's mockup choices, "ok แก้ให้หมด"): O4-A order page (one card per booking with "ดูการจอง ›"; total, paid time and attempts in the side column), O9-A booking page (its own share "ชำระแล้ว ฿1,300.00" with "ดูการชำระเงิน ›"), the unpaid cancel on the order pay page only (O3), and before payment (O8, O11) the other booking may be named to explain the order total. Order page title "คำสั่งซื้อ".
  - The abandoned branch `feat/booking-my-bookings-per-leg` (per-leg My Bookings) is not merged; deleting it needs the user's OK.

## Open items / next steps

- [x] Round-trip order cancel (O3, cancel on the pay page) has an E2E: `e2e/round-trip.spec.ts`, own account `roundTripCancelCustomer`; the file runs serially because both tests take seats from the back of the same two trips (PR #31).
- [x] A booking cancelled with its order (its sibling's trip was cancelled before payment) got its mockup (`.context/mockups/cancelled-with-order/frames.html`; user picked W1A + W2 + W3, two buttons, 2026-12-10): the banner and the My Bookings notice name the other booking and its trip (`cancelledWith`), and the booking page offers "ค้นหาเที่ยวไป-กลับใหม่" plus "จองเฉพาะเที่ยวนี้ใหม่" (PR #33).
- [x] Follow-ups to PR #33 (PR #34): an integration test (`TestCancelTrip_CustomerCancelledOrderNamesNoOther`) pins that a round trip the customer cancelled reads `cancelledWith` null through the DB path even after the other booking's trip is cancelled. When both days of a round trip are past, `homeHref` now sends `return` = the day after the form's departure (the form's own default), so "ค้นหาเที่ยวไป-กลับใหม่" opens a round-trip form instead of one-way.

- [ ] Minor, deferred from reviews:
  - If a user who already holds seats empties the outbound, the return still accepts up to that many picks. Continue stays disabled, so no wrong hold can be sent.
  - The "lost seat" flag comes back after its tab was viewed.
  - Container logic in `seat-page.tsx` (about 460 lines) is untested. A `useRoundTripLegs` hook would split it.
  - The return board looks limit-blocked until an outbound seat is picked.
  - The checkout re-hold failure does not name the leg.
  - The `RoundTripResults` / `NoReturnNotice` flows have no behaviour tests.
  - The resolver cast in `search-form.tsx`.
- [ ] Remaining differences from the frames, accepted:
  - The search form keeps the live form's labels and layout ("ขาไป/ขากลับ", "ค้นหา", stacked dates on mobile). R1 drew "วันไป/วันกลับ", which the live form never used.
  - The R5 aside leg labels are plain text.
  - The R11 error is one paragraph.
  - The resume banner hides the route below lg (as today).
- [ ] Filters per leg come with feature 05.

## Gotchas

- `TripTypeToggle`: the label's `::before` tap target covers the radio. In Playwright, click the label (test id `trip-type-round`), not the input.
- E2E uses its own seeded account `roundTripCustomer`, because a user has only one hold at a time. It picks seats from the back of the bus, because `seat-hold.spec` holds 1A/1B on the same trip.
- `pickReturnDate` compares against the departure month. The return picker opens on the departure month, not today's.

## Key files

- Search and results: `src/features/trips/{utils/search-params.ts,utils/legs-in-order.ts,utils/return-choice.ts,components/round-trip-*.tsx,components/no-return-notice.tsx}`
- Seats and hold: `src/features/seat-hold/{components/seat-page.tsx,components/leg-tabs.tsx,components/round-trip-seat-summary.tsx,utils/hold-decision.ts,utils/round-trip-selection.ts,hooks/use-seat-hold-flow.ts}`
- Shared: `src/lib/trip-urls.ts`, `src/lib/api-error.ts` (`unavailableSeatsByLeg`), `src/types/hold.ts` (`HoldLegInput`)
