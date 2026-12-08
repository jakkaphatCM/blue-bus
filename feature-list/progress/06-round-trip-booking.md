# 06 — Round-trip booking

Spec: [features/06-round-trip-booking.md](../features/06-round-trip-booking.md)
Last updated: 2026-12-08

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done (no change in 06) | Two-leg holds, bookings, payment, tickets, PDF and cancellation were built in features 08–15. 06 added nothing to the API. |
| Client | done, PR pending | RT-01..05: search with a return date, two-step results, a two-tab seat page, one hold for both legs. E2E in `e2e/round-trip.spec.ts`. |
| Backoffice | n/a | |

## Decisions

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
    - A pending booking counts as "go back to it" only when it has the same legs, in order, and the same seats.
    - On a one-way page of its outbound, a round-trip hold or booking is replaced only after the B6 question.
  - **Checkout draft.** The sessionStorage key is still the fixed `CHECKOUT_DRAFT_KEY`. Only the stored match value changed, to the leg trip IDs joined by "+", so old one-way drafts still match.
  - **Shared helpers.** URL helpers used by several features live in `src/lib/trip-urls.ts` (`seatsHref`, `seatsHrefForLegs`, `resultsHref`). The leg pill is `src/components/leg-chip.tsx`.
  - **Labels.** New UI uses "ขาไป / ขากลับ". The existing `/hold` copy keeps "เที่ยวไป / เที่ยวกลับ".

## Open items / next steps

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
