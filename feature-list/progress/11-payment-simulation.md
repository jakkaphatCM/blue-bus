# 11 — Payment simulation (and Omise test mode)

Spec: [features/11-payment-simulation.md](../features/11-payment-simulation.md)
Last updated: 2026-12-17

## Status

| App | State | Notes |
| --- | --- | --- |
| API | done; Omise test mode (2026-12-17, branch feat/payment-omise-test-mode): `PAYMENT_GATEWAY=omise` charges cards through Omise, poller and refund workers; simulator stays the default; real refunds at every refund point. Earlier: done; order payments in PR #30 | Payments, tickets, signed callback endpoint, durable callback outbox and worker, P4 refusal in `POST /holds`. Since 2026-12-09 attempts are on the order: `POST /orders/:orderId/payments` (was `/bookings/:id/payments`). |
| Client | done; Omise's pre-built card form (OmiseCard, test keys only) when the order's gateway is omise, simulator form otherwise (E2E uses the simulator); earlier: since 2026-12-09 `/orders/{id}/pay` and the order page `/orders/{id}` | `/bookings/{id}/pay` (simulator form, waiting state), attempts list, confirmed/refund states on the booking page, P4 message in the replace sheet. E2E: client `pnpm e2e` 13/13 passed (incl. `e2e/payment.spec.ts`) and backoffice `pnpm e2e` 9/9 passed, on 2026-12-04. Browser checks on the dev stack at 390px, 1280px and 2560px: pay form, missing-reason error, failure + attempts, success with duplicate callback (one succeeded payment, two tickets, seats booked with `hold_id` null, verified in DB), confirmed page, late-callback waiting, P4 seat sheet, and the expired + `refund_required` page (late callback arrived 2s after the deadline: booking expired, payment `refund_required`, seat released, no tickets). |
| Backoffice | Admin payment view: feature 21, done; shows gateway, charge id and refund state for Omise attempts (2026-12-17) | Payment card on `/admin/bookings/[id]` with attempts and the `refund_required` explanation. |

## Decisions

Design: `.context/plans/2026-12-04-01-payment-design.md`.

- P1: this feature creates `tickets` and issues them in the confirmation transaction (TECH-06, one ticket set), so feature 12 only adds QR, view and PDF on top.
- P2: simulator controls (outcome, failure reason, "send the callback twice", "send it after the deadline") are always visible, not behind a dev flag; the pay page is its own route.
- P3: durable outbox plus worker plus a real signed HTTP callback (HMAC-SHA256), so the callback path is the same one a real gateway would use.
- P4: `POST /holds` with `replaceBookingId` answers 409 `PAYMENT_IN_PROGRESS` while the booking has a `pending` attempt; nothing changes. After the result or the deadline a new hold works as before. (2026-12-09: `replaceOrderId`, judged on the order's attempts.)
- 2026-12-04 (ruling): an `Idempotency-Key` already used on another booking of the same user answers 400 `VALIDATION_FAILED` (field `Idempotency-Key`, `INVALID_VALUE`); returning another booking's attempt would mislead the pay page.
- 2026-12-04 (ruling): `BOOKING_NOT_PAYABLE` carries `status` in `fields[0]` (field `bookingId`, params `{status}`), like `PENDING_BOOKING_EXISTS`.
- 2026-12-04 (ruling): `expireLockedBooking` is shared by the sweeper and the callback and takes no `now`; the caller judges the deadline under the lock with its own `now`. (2026-12-09: now `expireLockedOrder` in `order_expire.go`, same contract.)
- 2026-12-04 (ruling): the client ties the idempotency key to the latest attempt id, so a retry after an unseen network error or 5xx reuses the key, while a new attempt after a seen result gets a fresh one.
- 2026-12-04 (ruling): the booking page polls every second until 30s after the deadline while the latest attempt reads `expired`, so a late callback turns into the refund notice without a reload. (2026-12-09: the order page owns this polling.)
- 2026-12-04 (final review): `GetBooking` and `CurrentBooking` read in one snapshot (`InReadSnapshot`); before, a confirm committing mid-read gave a pending booking with a succeeded attempt and tickets, and the client stopped polling. The client also treats "pending booking, latest attempt succeeded" as still awaiting, as a second guard.
- 2026-12-04 (final review): every `GET /bookings/{id}` fetch syncs the cached current booking (`syncCurrentBooking`): no longer pending clears it, a moved-on latest attempt refetches it. `BOOKING_NOT_PAYABLE` on the pay page reloads the booking so the page closes to the booking page.
- 2026-12-04 (final review): the refund notice reads `paymentStatus` (Go's `PaymentSummary`), never the attempts list.

- 2026-12-09 (design `.context/plans/2026-12-08-04-round-trip-as-two-bookings-design.md`, plan `.context/plans/2026-12-08-05-round-trip-as-two-bookings.md` (Decisions 1–10), frames `.context/mockups/round-trip-two-bookings/frames.html` O1–O11): an attempt pays the whole order (`amount` = order total). Decision 3 (user): a success confirms every booking or none; if any booking cannot confirm (trip departed or cancelled, seat no longer held) the whole attempt ends `refund_required`, or `refunded` when a trip is cancelled (the trip-cancel exception now covers the order, any booking `trip_cancelled` or any trip cancelled).
- 2026-12-09 (Decision 4): payment status `refunded` now means only the whole-attempt refund at callback. A later per-booking refund (cancellation approved, trip cancelled after payment) is a `booking_refunds` row and the attempt stays `succeeded`; migration 000021 turned each old approval refund back into `succeeded` plus one refund row per booking. `models.ShownPaymentStatus` (order and booking summary) and `Payment.ShownStatusOn(order)` are the only definitions.
- 2026-12-09: the order page (O4-A) is the receipt: bookings with "ดูการจอง ›", total, paid time, attempt history (PAY-04) and the `refund_required` / late-success / trip-cancel explanations for the whole order. The booking page shows only its own share and `latestPaymentStatus`, never the attempts. A paid order whose bookings were later cancelled reads "ชำระเงินสำเร็จ เมื่อ {time} น. · ภายหลังยกเลิก N รายการ" (user copy choice).
- 2026-12-09: `BOOKING_NOT_PAYABLE` now has field `orderId` and order statuses (`paid`, not `confirmed`).

- 2026-12-17 (Omise test mode, design `.context/plans/2026-12-17-03-omise-test-payments-design.md`, D1-D10): a `payments` row remembers its gateway; the simulator path is untouched and stays the default; Omise charges are created outside any transaction, settled by a poller (no webhooks), refunds go through a `payment_refunds` outbox worker. User decisions: test mode only (`skey_test_` / `pkey_test_` enforced), card only, keep the simulator, real refunds at every refund point (callback `refund_required`, trip cancel, approved cancellation, admin cancel), and on an amount mismatch refund the amount Omise actually charged (a non-THB charge is a manual refund).
- 2026-12-17 (live findings, real test keys): Omise `/search` lags ~5s behind charge creation (the chargeless adopt path tolerates it with its 2 min window); Omise returns currency `"THB"` uppercase, which the fake gateway hid (every success went `refund_required` until fixed; the comparison is case-insensitive now); Omise.js works over `http://localhost` in test mode; the test account has no 3-D Secure, so the 3DS redirect path is covered only by tests with a fake gateway; a flaky network to api.omise.co exercised the ambiguous-create path live: the attempt stayed pending, no charge existed, and the poller failed it `bank_unavailable` at the 2 min give-up (correct for that case). Adopting a charge found by search is covered by tests with a fake gateway only, not seen live.

- 2026-12-17 (final review fixes): the charge call is bounded at 6s (`OmiseCreateChargeTimeout`) so the response beats the 10s write timeout; the poller has its own 2 min lease (`OmisePollLease`); the Omise client, poller and refund worker run whenever `OMISE_SECRET_KEY` is set, so switching `PAYMENT_GATEWAY` back to the simulator (shared dev DB) still finishes Omise attempts and refunds; a charge that succeeds after the 2 min give-up queues a refund of the charged amount and the attempt stays `failed`; a 401/403 from Omise (our key) fails `bank_unavailable`, not `card_declined`; a refund job re-lists once before ending `failed`.
- 2026-12-17 switched the client to OmiseCard (Omise's pre-built form) instead of our own card fields: card data stays in Omise's iframe (PCI scope SAQ A) and card-brand rules are maintained by Omise; the pay button opens it with the total in satang.

## Open items / next steps

- [ ] Omise: webhooks (`charge.complete` plus `Omise-Signature`) instead of polling only; PromptPay; an Admin retry button for a `failed` refund job.
- [ ] Omise: the admin booking page does not auto-refresh while a refund is pending; the charge id is not shown on the mobile admin card.
- [ ] Omise: refund metadata carries the internal numeric `booking_refund_id`; consider the public id only.
- [ ] Omise: the pay page still offers pay-again after a `refund_required` attempt while the order is payable (reachable only through an amount mismatch).
- [ ] Two early test charges ended `refund_required` without a refund job before the THB fix (`chrg_test_6a182t99i5q453u7l14` and the scenario-2 retry); refund by hand in the Omise dashboard if wanted.

- [x] The order page refetches a pending order 500 ms after its deadline (server clock), then 1 s polls until the API reads it expired (`useOrder` `refetchAtDeadline`) (PR #31).

- [x] E2E: client `pnpm e2e` 13/13 passed (incl. `payment.spec.ts`) and backoffice `pnpm e2e` 9/9 passed, on 2026-12-04.
- [x] Browser checks on the dev stack at 390px, 1280px and 2560px: pay form, missing-reason error, failure + attempts, success with duplicate callback (one succeeded payment, two tickets, seats booked with `hold_id` null, verified in DB), confirmed page, late-callback waiting, P4 seat sheet, and the expired + `refund_required` page (late callback arrived 2s after the deadline: booking expired, payment `refund_required`, seat released, no tickets).
- [x] Admin payment view: feature 21 (backoffice booking detail, 2026-12-11).
- Payment status keeps its meaning with Omise: `refund_required` still means the whole attempt is owed back and nothing turns it into `refunded`. For an Omise attempt the money moves through its `payment_refunds` job (pending, succeeded with the Omise refund id, or failed for a manual refund); that job's status, not the payment status, says whether the money went back. A simulator attempt has no job (nothing to move).
- [x] E-ticket view, QR token, PDF: done in feature 12 (the confirmed page's "ดู e-ticket" button opens `/bookings/{id}/tickets`).
- [x] Explain a trip-closed refund on the admin booking page (feature 21, 2026-12-11); the client booking and pay pages are unchanged. Before this: today the booking just reads expired with a refund notice and the API only logs it at Warn.
- [ ] Minor, deferred from reviews: reason select starts on the placeholder; focus lost when the replace sheet swaps to waiting.
- [x] Sequential callback delivery no longer outlasts its lease (2026-12-16): `CallbackBatch` is 5, so a batch takes at most 25s against the 30s lease. Shrinking the batch keeps the 30s retry delay; a longer lease would have slowed the retry after a failed delivery. Pinned by `TestCallbackLease_CoversFullBatch`.
- Known difference: the expired + `refund_required` page still shows the feature-10 "หมดเวลา 00:00" strip on desktop (mockup D5 has none).
- Known difference: the mockup is inconsistent on the "กลับหน้าแรก" link colour (D4 brand, D5 ink); the app uses brand everywhere.

## Gotchas

- CORS: any new request header the client sends must be in `DefaultCORSConfig().AllowHeaders` (`internal/engine/cors.go`); a missing one fails the browser preflight as a network error (`Idempotency-Key` did).
- CORS allow-list must include every custom request header the client sends; API tests and curl skip preflight, so only the browser catches a miss.
- After changing API code, restart `go run` (no reload); a running process keeps the old handlers.
- The API refuses to start without `PAYMENT_CALLBACK_SECRET` (at least 32 bytes, the `.env.example` placeholder is refused). Add it to `apps/blue-bus-api/.env` and run `task migrate:up`.
- `PAYMENT_CALLBACK_URL` must point at the API's own port per stack (`:8080` dev, `:8081` client E2E, `:8082` backoffice E2E); otherwise the worker keeps the row undelivered and the payment stays `pending`, then reads `expired` after the deadline.
- E2E: a paid booking leaves its seats `booked`, and they link to bookings only through `booking_items`, which cascade away with the users. Global setup resets them (`UPDATE trip_seats ... WHERE status = 'booked'`) after `DELETE FROM users`; without it a second run finds the seats taken.
- The pay spec uses its own account (`payingCustomer`) and trip 2 seats 3A/3B, so it can run in parallel with the booking spec.
- After a payment the client lands on `/orders/{id}`, not `/bookings/{id}`; E2E follows the order page's booking card links (`order-booking-view`).
- Callback delay in E2E is 1s plus the worker poll (1s), so the spec waits up to 15s for "ยืนยันแล้ว".
- `task test:integration` hardcodes `./...` and ignores `-- -run`; see the global notes for a focused run.
- Shown payment status adds `expired` (a `pending` attempt whose booking is no longer pending), derived, never stored.
- Omise: never make an Omise call inside a transaction (commit first, call, then a second transaction); card data is entered in Omise's iframe (OmiseCard) and never touches our code, axios or the API.
- Omise: `/search` lags ~5s and currency comes back uppercase `THB`; compare case-insensitively and do not treat an early empty search as final.

## Key files

- `apps/blue-bus-api/internal/usecase/payment.implem.go` (`settleSuccess`)
- `apps/blue-bus-api/models/payment.go` (`ShownPaymentStatus`, `ShownStatusOn`)
- `apps/blue-bus-client/src/features/booking/components/{pay-page,order-page,order-cancel}.tsx` (`/orders/[id]/pay`, `/orders/[id]`)
- `apps/blue-bus-api/internal/worker/` (callback worker)
- `apps/blue-bus-client/src/features/booking/` (pay page, booking states)
- `apps/blue-bus-client/e2e/payment.spec.ts`
