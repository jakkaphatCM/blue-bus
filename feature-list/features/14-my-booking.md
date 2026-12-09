# My Booking

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| MYB-01 | **Upcoming trips.** Confirmed bookings with future departures. | U | P0 | Sorted by nearest departure. A round trip is two bookings, listed separately. | BKG-05 |
| MYB-02 | **Booking history.** Past, cancelled and expired bookings. | U | P0 | Each entry shows reference, route, date and status. | BKG-05 |
| MYB-03 | **Booking details.** Trip, passengers, seats, price, payment status and check-in status per ticket. | U | P0 | Only the owner can open it. Data matches the admin view. | BKG-05 |
| MYB-04 | **Ticket access.** Open e-tickets and PDF from the booking. | U | P0 | Available only for confirmed bookings. | TKT-02, TKT-04 |
| MYB-05 | **Resume pending payment.** Continue an unpaid booking with a live hold. | U | P1 | Pending booking shows "Continue to payment" with the correct countdown. | HOLD-08, PAY-01 |
