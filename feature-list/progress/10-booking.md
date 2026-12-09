# 10 — Booking

Spec: [features/10-booking.md](../features/10-booking.md)
Last updated: 2026-12-09

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done, merged (PR #8); orders in PR `feat/booking-round-trip-two-bookings` | Since 2026-12-09: `POST /orders` (was `POST /bookings`), `GET /orders/current` (was `GET /bookings/current`), `GET /orders/:id`, booking reads per booking, replacement with `replaceOrderId`, order expiry in the hold sweeper. |
| Client | done, merged (PR #8); pay button now links to `/pay` (feature 11) | `/booking` (form, review, expired states), `/bookings/{id}`, resume banner, replace-booking sheet. Checked in a browser at 390px and 1280px against the mockup (all frames except M1d, which needs a second user); `pnpm e2e` passes (12 specs). |
| Backoffice | n/a | |

## Decisions

Design: `.context/plans/2026-12-03-01-booking-design.md`.

- B1: scope is feature 10 only; the pending-booking page had a disabled pay button until feature 11, which now links it to `/bookings/{id}/pay`.
- B2: a new hold cancels the customer's pending booking in the same transaction.
- B3: UI follows `.context/mockups/booking/index.html`.
- B4: separate booking tables; seats stay held through the `converted` hold.
- B5: the 15-minute cutoff gates starting a hold, not finishing one, so confirm uses `StillScheduled` (scheduled only, no cutoff, ATR-05: closing booking no longer refuses an existing hold), not `BookableTrips`.
- B6: cancelling a live pending booking needs consent: 409 `PENDING_BOOKING_EXISTS`, then resend with `replaceBookingId`. (2026-12-09: the pending order and `replaceOrderId`; the error params are `{orderId, references}`, so the client names every booking it would cancel.)
- B7: per-passenger identity document (national ID with check digit, or passport); the API returns `idLast4` only.
- B8: travel duration is computed by the client from departure and arrival.
- B9: after the hold runs out while filling, "จองที่นั่งเดิมต่อ" re-holds the same seats through `POST /holds`; the draft is keyed by trip.
- 2026-12-04 (from feature 11, P4): replacing a pending booking is refused with 409 `PAYMENT_IN_PROGRESS` while it has a `pending` payment attempt; B6 consent applies again once the attempt has a result or the deadline passes.
- 2026-12-03 (ruling): `IsStillScheduled` (was `IsOpenForBooking`) runs after `LockByHold`, under the seat lock, so an admin close cannot slip between check and booking; payment must do the same.
- 2026-12-03 (ruling): `replaceBookingId` is ignored when there is no live pending booking (none, or already past its deadline: that one is expired and replaced without consent); there is nothing to protect. (Same rule for `replaceOrderId` since 2026-12-09.)
- 2026-12-03 (ruling): per user at most one active hold or one pending booking, kept under the `users` row lock; the unique index is a backstop that should never fire.
- 2026-12-03 (ruling): the checkout draft stores the signed-in user id and is shape-validated on load; a draft from another user or with a wrong shape is ignored (it holds full ID numbers).
- 2026-12-03 (user): the ID and phone inputs stop at their valid length (13 national-ID digits, 9 passport alphanumerics, 10 phone digits); separators are accepted before the cap and dropped after it (`utils/input-filters.ts`). The schema stays the authority for too-short values.
- 2026-12-03 (user): the whole client scales on wide screens (root `clamp(100%, 0.8333vw, 137.5%)`, sizes in rem); see CLAUDE.md.
- 2026-12-03 (ruling): a booking's seats are ordered by the bus's row/column order (as the hold view does), not by `seat_no` text (`10A` would sort before `2A`).

- 2026-12-09 (design `.context/plans/2026-12-08-04-round-trip-as-two-bookings-design.md`, plan `.context/plans/2026-12-08-05-round-trip-as-two-bookings.md` (Decisions 1–10), frames `.context/mockups/round-trip-two-bookings/frames.html` O1–O11): a checkout is one order with one booking per trip (see 06). `bookings.status` and `expires_at` stay stored, copied from the order in the same transaction (Decision 1), so the booking SQL is unchanged; `booking_items.leg_index` stays and is always 0 (Decision 2). Passengers are copied onto each booking. At most one pending order per user (`orders_one_pending_per_user`).
- 2026-12-09 (Decision 3): `replaceBookingId` became `replaceOrderId` (the order's public ID). The P4 refusal (`PAYMENT_IN_PROGRESS`) moved to the order's attempts.
- 2026-12-09 (ruling): a booking read carries `pendingOrder` (`{total, others[{reference,total}]}`), non-null only while its order is pending, so the booking page (O8) and My Bookings (O11) can explain the order total; after payment it is null and only the order page names the other booking.
- 2026-12-09 (migration 000021): every legacy booking got an order; every two-leg booking was split (leg 1's items, copied passengers, tickets and check-in rows move to a new booking with a new reference in the same order). The down migration is lossy and refuses while any order has two bookings; after the refusal run `migrate force 21` before retrying. `bluebus_test` is at v21.

## Open items / next steps

- [ ] Minor, client (deferred from reviews): `TRIP_NOT_BOOKABLE` reselect link goes to a closed trip's seat page; the redirect trusts a cached pending booking without a deadline check; `checkout-page.tsx` is 445 lines / 5 components; the replace sheet keeps its cancel link active while replacing, flattens seats of all legs and duplicates `PopoverSheet` dialog wiring; `useSeatHoldFlow` decisions are untested (could be a pure function); a test seeds `booking: null` in `writeCreatedHold`.
- [ ] Minor, validation: whitespace/ß drift between client and server normalization; gaps in `passenger-schema` tests; `toBookingRequest` duplicates email normalization.
- [ ] Minor, API tests and docs: worker test lacks an error-log assertion; a bare `{}` block in the concurrency test; no router test for `HOLD_EXPIRED`, unknown-id 404 and current-after-deadline; doc comment says `heldBooking` but the func is `hold`.
- [ ] M1d (re-hold refused because another customer took a seat) has not been checked in a browser.
- [x] Payment (feature 11) took over the pay button and `confirmed`, following the lock order and checking `IsStillScheduled` under the seat lock; see [11-payment-simulation.md](11-payment-simulation.md).

## Gotchas

- The converted hold keeps the seats until payment: `trip_seats.hold_id` stays set, and the hold stays `converted` even if the booking expires.
- The shown status is derived: `pending_payment` with `expires_at <= now` reads `expired` (`models.Booking.StatusAt`), whether or not the sweeper has run.
- Two bookability predicates: `BookableTrips` (with the 15-minute cutoff) for search, trip details and starting a hold; `StillScheduled` (scheduled only, no cutoff, ATR-05) for confirm and payment.
- The sample national ID in the plan had a wrong check digit; the valid fixture is `1-1037-01234-52-1` (`idLast4` "4521").
- `EXPIRED_HOLD_GRACE_MS` on the client also covers a pending order's own seats (see CLAUDE.md).
- A legacy two-leg booking split by 000021 keeps its reference on leg 0; leg 1 gets a new reference, so a customer's old reference now names only the outbound.

## Key files

- `apps/blue-bus-api/internal/usecase/booking.implem.go`, `order.implem.go`, `order_expire.go`
- `apps/blue-bus-api/migrations/000021_create_orders.{up,down}.sql` (+ `testdata/000021_*.sql`)
- `apps/blue-bus-api/internal/repository/` (booking repository, `StillScheduled`)
- `apps/blue-bus-api/internal/worker/` (hold and booking expiry)
- `apps/blue-bus-client/src/features/booking/`
- `apps/blue-bus-client/e2e/booking.spec.ts`
