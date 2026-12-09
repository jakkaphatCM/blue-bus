# E-Ticket

Role key: U = User, A = Admin, S = Staff. Priority: P0 critical, P1 important, P2 optional.

| ID | Feature and description | Role | Priority | Acceptance criteria | Depends on |
| --- | --- | --- | --- | --- | --- |
| TKT-01 | **Ticket issuance.** One ticket per passenger per booking (one trip) on confirmation. | System | P0 | Tickets never exist for unpaid bookings. A 2-passenger round trip yields 2 tickets on each of its 2 bookings. | PAY-02 |
| TKT-02 | **E-ticket view.** Booking reference, passenger, trip, seat, QR code and status on screen. | U | P0 | All fields match the booking. Ticket shows in the active language. | TKT-01 |
| TKT-03 | **QR code.** Unique scannable code per ticket. | U | P0 | Code scans from a phone screen and from the printed PDF. It holds a signed token and no personal data. | TKT-01, QR-04 |
| TKT-04 | **PDF download.** Downloadable PDF with every ticket in the booking. | U, A | P0 | PDF contains reference, passengers, trips, seats and QR codes. Thai text renders correctly. Only the owner or Admin can download. | TKT-02, OBJ-02 |
| TKT-05 | **PDF storage.** Generated PDF kept in object storage and reused. | System | P1 | Second download does not regenerate. A missing file is regenerated on demand. | TKT-04, OBJ-02 |
| TKT-06 | **Ticket invalidation.** Tickets of cancelled bookings or trips stop working. | System | P0 | Ticket shows Cancelled to the customer and fails staff verification. | CXL-01, ATR-06 |

Simplified approach: one fixed PDF template containing all tickets of a booking.
