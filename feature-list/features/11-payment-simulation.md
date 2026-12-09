# Payment Simulation

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| PAY-01 | **Mock payment page.** Shows amount, reference and countdown with "Simulate success" and "Simulate failure". | U | P0 | Page is clearly labelled as a simulation. Only the booking owner can open it. | BKG-03 |
| PAY-02 | **Payment success.** Pays the order: confirms every booking of it, books the seats and issues tickets. | U | P0 | All of it happens together for every booking of the order, or nothing does and the payment is refunded in full. Seats change to booked on other users' maps. | PAY-01, PAY-07 |
| PAY-03 | **Payment failure.** Failed attempt leaves the booking payable. | U | P0 | Booking stays pending, the hold and timer continue, and a reason is shown. | PAY-01 |
| PAY-04 | **Payment retry.** Try again after a failure while the hold is alive. | U | P1 | A new attempt is possible until the deadline. Earlier attempts remain visible on the order page. | PAY-03 |
| PAY-05 | **Payment timeout.** Payment must finish before the hold deadline. | U | P0 | After the deadline the payment actions are disabled and the booking shows Expired. | HOLD-04, BKG-07 |
| PAY-06 | **Payment status.** Visible in booking details. | U, A | P0 | Status matches the lifecycle in cross-cutting/booking-lifecycle.md. | PAY-01 |
| PAY-07 | **Simulated callback.** The simulator notifies the system of the result, separate from the browser. | System | P0 | Booking is confirmed by the callback, not by the browser redirect. Closing the browser after paying still confirms the booking. | PAY-01 |
| PAY-08 | **Idempotent confirmation.** Repeated callbacks or double clicks have one effect. | System | P0 | Any number of identical success events yields one paid order, one payment record, and one confirmation and one ticket set per booking. | PAY-07 |
| PAY-09 | **Late success after expiry.** Success arrives after the hold expired. | System | P0 | Booking is not revived. Payment is marked for simulated refund and the customer sees an explanation. | PAY-05, PAY-07 |
| PAY-10 | **Duplicate-callback demo trigger.** Simulator option to send the same callback twice. | U | P2 | Using it produces no duplicate booking, payment or ticket. | PAY-08 |

Simplified approach: a built-in simulator sends a signed callback. The payment timeout shares the seat hold deadline, so there is one timer for the user and one expiry rule for the system.
