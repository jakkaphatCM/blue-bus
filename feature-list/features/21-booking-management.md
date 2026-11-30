# Booking Management

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| ABK-01 | **Booking list.** Paginated, newest first. | A | P0 | Shows reference, customer, route, date, booking status and payment status. | BKG-03 |
| ABK-02 | **Search bookings.** By reference, passenger name or customer email. | A | P0 | Partial matches work for names and email; reference matches exactly. | ABK-01 |
| ABK-03 | **Filter bookings.** By booking status, payment status, trip and date range. | A | P0 | Filters combine. Cancelled bookings can be isolated. | ABK-01 |
| ABK-04 | **Booking details.** Passengers, seats, legs, booking, payment, cancellation and check-in status. | A | P0 | Matches the customer's view and adds payment attempts. | ABK-01 |
| ABK-05 | **Booking timeline.** Ordered record of created, paid, cancelled and checked-in events. | A | P1 | Each event shows time and actor. | ABK-04 |

Admin cancellation of a booking is covered by CXL-06 in 15-cancellation.md.
