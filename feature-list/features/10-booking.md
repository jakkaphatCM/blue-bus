# Booking

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| BKG-01 | **Passenger information.** Full name and an identity document (Thai national ID card or passport, with its number) per passenger, plus one contact phone and email for the booking. | U | P0 | Every seat has a passenger name and an identity document. Thai and Latin characters are accepted in names. A national ID number has 13 digits and a valid check digit; a passport number has 6–9 Latin letters or digits. Invalid contact details are rejected. After entry, the customer sees only the last 4 characters of a document number. | HOLD-01 |
| BKG-02 | **Booking review.** Trips, seats, passengers, price breakdown and total before payment. | U | P0 | Each booking's total equals its seats times its trip's price; the total due is the sum of the order's bookings (one per trip). User can go back to edit passengers without losing the hold. | BKG-01 |
| BKG-03 | **Create booking.** Convert a live hold into one booking per trip, created together as one order awaiting payment. | U | P0 | Requires a live hold owned by the user. A booking on an expired hold is refused. A round-trip hold creates both bookings or neither. Submitting twice creates one order. | BKG-02, HOLD-04 |
| BKG-04 | **Booking reference.** Short unique code for each booking. | U, A, S | P0 | Reference is unique and avoids look-alike characters. It appears on the confirmation, tickets and My Booking. | BKG-03 |
| BKG-05 | **Booking status.** Status visible to the customer and Admin. | U, A | P0 | Status always matches the lifecycle in cross-cutting/booking-lifecycle.md and is shown in the active language. | BKG-03 |
| BKG-06 | **Booking confirmation.** Confirmation page after successful payment. | U | P0 | Shows reference, trip summary and ticket access. Reloading the page does not repeat any action. | PAY-02 |
| BKG-07 | **Booking expiry.** Unpaid bookings expire with their hold. | U | P0 | Status becomes Expired at the deadline and seats are free. Expired bookings cannot be paid. | HOLD-04 |
| BKG-08 | **Price snapshot.** Booking keeps the price at the time of booking. | U, A | P0 | A later price edit by Admin does not change existing bookings. | BKG-03 |
